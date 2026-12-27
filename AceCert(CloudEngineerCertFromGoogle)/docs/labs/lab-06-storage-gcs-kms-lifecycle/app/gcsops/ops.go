package gcsops

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iamcredentials/v1"
	"google.golang.org/api/iterator"
)

type StepOutcome struct {
	StepID string `json:"step_id"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

type BucketMetadata struct {
	RPO               string
	Placement         []string
	DefaultKMSKeyName string
	UBLA              bool
	Versioning        bool
	LifecycleCount    int
}

type StorageBackend interface {
	InspectBucket(ctx context.Context, bucketName string) (BucketMetadata, error)
	WriteObject(ctx context.Context, bucketName, objectName, contentType string, data []byte) (generation int64, kmsKey string, err error)
	CountObjectVersions(ctx context.Context, bucketName, prefix string) (int, error)
	GenerateKeylessV4SignedURL(ctx context.Context, bucketName, objectName, signerSA string) (string, error)
	DeleteLiveObject(ctx context.Context, bucketName, objectName string) error
	RestoreGeneration(ctx context.Context, bucketName, objectName string, generation int64) (string, error)
	TryLegacyObjectACL(ctx context.Context, bucketName, objectName string) error
}

type GCPStorageBackend struct {
	ProjectID string
}

func (g GCPStorageBackend) InspectBucket(ctx context.Context, bucketName string) (BucketMetadata, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return BucketMetadata{}, err
	}
	defer client.Close()

	attrs, err := client.Bucket(bucketName).Attrs(ctx)
	if err != nil {
		return BucketMetadata{}, err
	}
	var placement []string
	if attrs.CustomPlacementConfig != nil {
		for _, loc := range attrs.CustomPlacementConfig.DataLocations {
			placement = append(placement, strings.ToUpper(loc))
		}
		sort.Strings(placement)
	}
	rpo := ""
	switch attrs.RPO {
	case storage.RPOAsyncTurbo:
		rpo = "ASYNC_TURBO"
	case storage.RPODefault:
		rpo = "DEFAULT"
	}
	return BucketMetadata{
		RPO:               rpo,
		Placement:         placement,
		DefaultKMSKeyName: attrs.Encryption.DefaultKMSKeyName,
		UBLA:              attrs.UniformBucketLevelAccess.Enabled,
		Versioning:        attrs.VersioningEnabled,
		LifecycleCount:    len(attrs.Lifecycle.Rules),
	}, nil
}

func (g GCPStorageBackend) WriteObject(ctx context.Context, bucketName, objectName, contentType string, data []byte) (int64, string, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return 0, "", err
	}
	defer client.Close()

	obj := client.Bucket(bucketName).Object(objectName)
	w := obj.NewWriter(ctx)
	w.ContentType = contentType
	if _, err := w.Write(data); err != nil {
		_ = w.Close()
		return 0, "", err
	}
	if err := w.Close(); err != nil {
		return 0, "", err
	}
	attrs, err := obj.Attrs(ctx)
	if err != nil {
		return 0, "", err
	}
	return attrs.Generation, attrs.KMSKeyName, nil
}

func (g GCPStorageBackend) CountObjectVersions(ctx context.Context, bucketName, prefix string) (int, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	it := client.Bucket(bucketName).Objects(ctx, &storage.Query{Prefix: prefix, Versions: true})
	count := 0
	for {
		_, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (g GCPStorageBackend) GenerateKeylessV4SignedURL(ctx context.Context, bucketName, objectName, signerSA string) (string, error) {
	iamSvc, err := iamcredentials.NewService(ctx)
	if err != nil {
		return "", err
	}
	return storage.SignedURL(bucketName, objectName, &storage.SignedURLOptions{
		Scheme:         storage.SigningSchemeV4,
		Method:         http.MethodGet,
		GoogleAccessID: signerSA,
		Expires:        time.Now().Add(15 * time.Minute),
		SignBytes: func(b []byte) ([]byte, error) {
			name := "projects/-/serviceAccounts/" + signerSA
			resp, err := iamSvc.Projects.ServiceAccounts.SignBlob(name, &iamcredentials.SignBlobRequest{
				Payload: base64.StdEncoding.EncodeToString(b),
			}).Context(ctx).Do()
			if err != nil {
				return nil, err
			}
			return base64.StdEncoding.DecodeString(resp.SignedBlob)
		},
	})
}

func (g GCPStorageBackend) DeleteLiveObject(ctx context.Context, bucketName, objectName string) error {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Bucket(bucketName).Object(objectName).Delete(ctx)
}

func (g GCPStorageBackend) RestoreGeneration(ctx context.Context, bucketName, objectName string, generation int64) (string, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return "", err
	}
	defer client.Close()

	bkt := client.Bucket(bucketName)
	src := bkt.Object(objectName).Generation(generation)
	dst := bkt.Object(objectName)
	if _, err := dst.CopierFrom(src).Run(ctx); err != nil {
		return "", err
	}
	rc, err := dst.NewReader(ctx)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	raw, err := io.ReadAll(rc)
	return string(raw), err
}

func (g GCPStorageBackend) TryLegacyObjectACL(ctx context.Context, bucketName, objectName string) error {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Bucket(bucketName).Object(objectName).ACL().Set(ctx, storage.AllUsers, storage.RoleReader)
}

func defaultHTTPGet(url string) (int, string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw), nil
}

func RunStorageDrill(ctx context.Context, projectID, bucketName, signerSA string, backend StorageBackend, httpGet func(string) (int, string, error)) ([]StepOutcome, error) {
	if backend == nil {
		backend = GCPStorageBackend{ProjectID: projectID}
	}
	if httpGet == nil {
		httpGet = defaultHTTPGet
	}

	var outcomes []StepOutcome

	meta, err := backend.InspectBucket(ctx, bucketName)
	if err != nil {
		return nil, err
	}
	metaOK := meta.RPO == "ASYNC_TURBO" && len(meta.Placement) == 2 && meta.DefaultKMSKeyName != "" && meta.UBLA && meta.Versioning && meta.LifecycleCount >= 3
	outcomes = append(outcomes, StepOutcome{
		StepID: "bucket-cmek-turbo-metadata",
		Passed: metaOK,
		Detail: fmt.Sprintf("rpo=%s, placement=%v, ubla=%v, versioning=%v, lifecycle_rules=%d", meta.RPO, meta.Placement, meta.UBLA, meta.Versioning, meta.LifecycleCount),
	})

	targetObj := "reports/audit-trail.txt"
	v1Text := "ACE Lab 06 — Generation v1 (Original Approved Record)\n"
	v2Text := "ACE Lab 06 — Generation v2 (Accidental Overwrite)\n"
	v1Gen, _, err := backend.WriteObject(ctx, bucketName, targetObj, "text/plain", []byte(v1Text))
	if err != nil {
		return nil, err
	}
	v2Gen, objKMS, err := backend.WriteObject(ctx, bucketName, targetObj, "text/plain", []byte(v2Text))
	if err != nil {
		return nil, err
	}
	verCount, err := backend.CountObjectVersions(ctx, bucketName, targetObj)
	if err != nil {
		return nil, err
	}
	cmekMatch := meta.DefaultKMSKeyName != "" && strings.Contains(objKMS, meta.DefaultKMSKeyName)
	outcomes = append(outcomes, StepOutcome{
		StepID: "versioned-cmek-uploads",
		Passed: verCount >= 2 && v1Gen != v2Gen && cmekMatch,
		Detail: fmt.Sprintf("v1_gen=%d, v2_gen=%d, total_versions=%d, encrypted_with_cmek=%v", v1Gen, v2Gen, verCount, cmekMatch),
	})

	signedURL, err := backend.GenerateKeylessV4SignedURL(ctx, bucketName, targetObj, signerSA)
	if err != nil {
		outcomes = append(outcomes, StepOutcome{
			StepID: "keyless-v4-signed-url",
			Passed: false,
			Detail: "SignBlob failed: " + err.Error(),
		})
		return outcomes, nil
	}
	httpCode, signedBody, err := httpGet(signedURL)
	signedOK := err == nil && httpCode == http.StatusOK && strings.Contains(signedBody, "Generation v2")
	outcomes = append(outcomes, StepOutcome{
		StepID: "keyless-v4-signed-url",
		Passed: signedOK,
		Detail: fmt.Sprintf("Unauthenticated GET via keyless V4 Signed URL returned HTTP %d (%d bytes)", httpCode, len(signedBody)),
	})

	if err := backend.DeleteLiveObject(ctx, bucketName, targetObj); err != nil {
		return nil, err
	}
	restoredBody, err := backend.RestoreGeneration(ctx, bucketName, targetObj, v1Gen)
	if err != nil {
		return nil, err
	}
	restoreOK := strings.Contains(restoredBody, "Generation v1")
	outcomes = append(outcomes, StepOutcome{
		StepID: "noncurrent-version-restore",
		Passed: restoreOK,
		Detail: fmt.Sprintf("Deleted live object and restored generation %d -> matches_v1=%v", v1Gen, restoreOK),
	})

	aclErr := backend.TryLegacyObjectACL(ctx, bucketName, targetObj)
	aclBlocked := aclErr != nil
	aclDetail := "Unexpectedly succeeded setting legacy ACL despite UBLA!"
	if aclBlocked {
		aclDetail = "UBLA properly rejected legacy per-object ACL mutation"
	}
	outcomes = append(outcomes, StepOutcome{
		StepID: "ubla-blocks-object-acls",
		Passed: aclBlocked,
		Detail: aclDetail,
	})

	allOK := true
	for _, o := range outcomes {
		if !o.Passed {
			allOK = false
			break
		}
	}
	if allOK {
		marker, _ := json.MarshalIndent(map[string]any{
			"completed_at_utc":         time.Now().UTC().Format(time.RFC3339),
			"restored_from_generation": v1Gen,
			"steps":                    outcomes,
		}, "", "  ")
		_, _, _ = backend.WriteObject(ctx, bucketName, "reports/drill-complete.json", "application/json", marker)
	}

	return outcomes, nil
}
