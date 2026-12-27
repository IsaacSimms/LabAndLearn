package gcsops_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"ace-labs/lab-06-storage-gcs-kms-lifecycle/app/gcsops"
)

type fakeBackend struct {
	kmsID    string
	genSeq   int64
	versions map[int64]string
	liveGen  int64
}

func (f *fakeBackend) InspectBucket(ctx context.Context, bucketName string) (gcsops.BucketMetadata, error) {
	return gcsops.BucketMetadata{
		RPO:               "ASYNC_TURBO",
		Placement:         []string{"US-CENTRAL1", "US-EAST1"},
		DefaultKMSKeyName: f.kmsID,
		UBLA:              true,
		Versioning:        true,
		LifecycleCount:    3,
	}, nil
}

func (f *fakeBackend) WriteObject(ctx context.Context, bucketName, objectName, contentType string, data []byte) (int64, string, error) {
	f.genSeq++
	if strings.HasSuffix(objectName, "audit-trail.txt") {
		f.versions[f.genSeq] = string(data)
		f.liveGen = f.genSeq
	}
	return f.genSeq, f.kmsID + "/cryptoKeyVersions/1", nil
}

func (f *fakeBackend) CountObjectVersions(ctx context.Context, bucketName, prefix string) (int, error) {
	return len(f.versions), nil
}

func (f *fakeBackend) GenerateKeylessV4SignedURL(ctx context.Context, bucketName, objectName, signerSA string) (string, error) {
	return "https://storage.googleapis.com/fake-signed/" + objectName, nil
}

func (f *fakeBackend) DeleteLiveObject(ctx context.Context, bucketName, objectName string) error {
	f.liveGen = 0
	return nil
}

func (f *fakeBackend) RestoreGeneration(ctx context.Context, bucketName, objectName string, generation int64) (string, error) {
	val := f.versions[generation]
	f.genSeq++
	f.versions[f.genSeq] = val
	f.liveGen = f.genSeq
	return val, nil
}

func (f *fakeBackend) TryLegacyObjectACL(ctx context.Context, bucketName, objectName string) error {
	return errors.New("400 Bad Request: Cannot use ACL API when uniform bucket-level access is enabled")
}

func TestRunStorageDrillFiveStepsPass(t *testing.T) {
	fb := &fakeBackend{
		kmsID:    "projects/p/locations/us/keyRings/r/cryptoKeys/ace-lab-06-key-1",
		genSeq:   1000,
		versions: map[int64]string{},
	}
	outcomes, err := gcsops.RunStorageDrill(
		context.Background(),
		"p",
		"ace-lab-06-vault-1",
		"signer@p.iam.gserviceaccount.com",
		fb,
		func(u string) (int, string, error) {
			return 200, fb.versions[fb.liveGen], nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 5 {
		t.Fatalf("got %d steps, want 5", len(outcomes))
	}
	for _, o := range outcomes {
		if !o.Passed {
			t.Fatalf("step %s failed: %+v", o.StepID, o)
		}
	}
}
