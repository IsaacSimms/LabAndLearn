package verifycommon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type CheckResult struct {
	CheckID string
	Title   string
	Passed  bool
	Detail  string
	Hint    string
}

type ScreenshotPrompt struct {
	Filename      string
	ConsolePath   string
	WhatToCapture string
}

type CommandResponse struct {
	ReturnCode int
	Stdout     string
	Stderr     string
}

type Runner interface {
	RunCLI(cmd []string, timeout time.Duration, dir string) CommandResponse
	HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string)
}

type ExecRunner struct{}

func (ExecRunner) RunCLI(cmd []string, timeout time.Duration, dir string) CommandResponse {
	if len(cmd) == 0 {
		return CommandResponse{ReturnCode: 1, Stderr: "empty command"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	c := exec.CommandContext(ctx, cmd[0], cmd[1:]...)
	if dir != "" {
		c.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return CommandResponse{
			ReturnCode: 124,
			Stdout:     stdout.String(),
			Stderr:     fmt.Sprintf("command timed out after %s: %s", timeout, strings.Join(cmd, " ")),
		}
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return CommandResponse{
				ReturnCode: exitErr.ExitCode(),
				Stdout:     stdout.String(),
				Stderr:     stderr.String(),
			}
		}
		return CommandResponse{
			ReturnCode: 127,
			Stdout:     stdout.String(),
			Stderr:     err.Error(),
		}
	}
	return CommandResponse{
		ReturnCode: 0,
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
	}
}

func (ExecRunner) HTTPProbe(method, url string, headers map[string]string, body []byte, timeout time.Duration) (int, string, map[string]string) {
	client := &http.Client{Timeout: timeout}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, err.Error(), map[string]string{}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error(), map[string]string{}
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	respHeaders := make(map[string]string, len(resp.Header))
	for k, vals := range resp.Header {
		if len(vals) > 0 {
			respHeaders[strings.ToLower(k)] = vals[0]
		}
	}
	return resp.StatusCode, string(raw), respHeaders
}

func RunGcloud(r Runner, args []string, project string, expectJSON bool, timeout time.Duration) (CommandResponse, any) {
	cmd := make([]string, 0, len(args)+4)
	cmd = append(cmd, "gcloud")
	cmd = append(cmd, args...)

	hasProject := false
	hasFormat := false
	hasQuiet := false
	for _, a := range args {
		if a == "--project" || strings.HasPrefix(a, "--project=") {
			hasProject = true
		}
		if a == "--format" || strings.HasPrefix(a, "--format=") {
			hasFormat = true
		}
		if a == "--quiet" {
			hasQuiet = true
		}
	}
	if project != "" && !hasProject {
		cmd = append(cmd, "--project="+project)
	}
	if expectJSON && !hasFormat {
		cmd = append(cmd, "--format=json")
	}
	if !hasQuiet {
		cmd = append(cmd, "--quiet")
	}

	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	resp := r.RunCLI(cmd, timeout, "")
	if !expectJSON || resp.ReturnCode != 0 {
		return resp, nil
	}
	trimmed := strings.TrimSpace(resp.Stdout)
	if trimmed == "" {
		return resp, []any{}
	}
	var parsed any
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		resp.Stderr = strings.TrimSpace(resp.Stderr + "\nJSON parse failure: " + err.Error())
		return resp, nil
	}
	return resp, parsed
}

func ResolveProjectID(r Runner, explicit string) (string, error) {
	if s := strings.TrimSpace(explicit); s != "" {
		return s, nil
	}
	for _, key := range []string{"PROJECT_ID", "GOOGLE_CLOUD_PROJECT", "CLOUDSDK_CORE_PROJECT", "TF_VAR_project_id"} {
		val := strings.TrimSpace(os.Getenv(key))
		if val != "" && val != "your-ace-sandbox-project-id" {
			return val, nil
		}
	}
	resp := r.RunCLI([]string{"gcloud", "config", "get-value", "project"}, 15*time.Second, "")
	cand := strings.TrimSpace(resp.Stdout)
	if resp.ReturnCode == 0 && cand != "" && cand != "(unset)" {
		return cand, nil
	}
	return "", errors.New("unable to determine GCP PROJECT_ID; pass --project <PROJECT_ID> or `source _shared/env.sh`")
}

func ResolveRegion(explicit, fallback string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	if v := strings.TrimSpace(os.Getenv("REGION")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("TF_VAR_region")); v != "" {
		return v
	}
	if fallback != "" {
		return fallback
	}
	return "us-central1"
}

func ResolveZone(explicit, fallback string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	if v := strings.TrimSpace(os.Getenv("ZONE")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("TF_VAR_zone")); v != "" {
		return v
	}
	if fallback != "" {
		return fallback
	}
	return "us-central1-a"
}

func ResolveSecondaryRegion(explicit, fallback string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	if v := strings.TrimSpace(os.Getenv("SECONDARY_REGION")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("TF_VAR_secondary_region")); v != "" {
		return v
	}
	if fallback != "" {
		return fallback
	}
	return "us-east1"
}

func LoadTerraformOutputs(r Runner, terraformDir string) map[string]string {
	out := map[string]string{}
	info, err := os.Stat(terraformDir)
	if err != nil || !info.IsDir() {
		return out
	}
	tfBin := os.Getenv("TERRAFORM_BIN")
	if tfBin == "" {
		localBin := filepath.Join(filepath.Dir(filepath.Dir(terraformDir)), ".bin", "terraform")
		if _, err := os.Stat(localBin); err == nil {
			tfBin = localBin
		} else {
			tfBin = "terraform"
		}
	}
	resp := r.RunCLI([]string{tfBin, "output", "-json"}, 20*time.Second, terraformDir)
	if resp.ReturnCode != 0 {
		return out
	}
	var raw map[string]struct {
		Value any `json:"value"`
	}
	if err := json.Unmarshal([]byte(resp.Stdout), &raw); err != nil {
		return out
	}
	for k, v := range raw {
		if v.Value != nil {
			out[k] = fmt.Sprint(v.Value)
		}
	}
	return out
}

func WriteReceipt(receiptPath, labID, labTitle, projectID, region string, results []CheckResult, screenshots []ScreenshotPrompt) error {
	if err := os.MkdirAll(filepath.Dir(receiptPath), 0o755); err != nil {
		return err
	}
	nowUTC := time.Now().UTC().Truncate(time.Second)
	nowLocal := nowUTC.Local()

	passCount := 0
	for _, r := range results {
		if r.Passed {
			passCount++
		}
	}
	overall := "INCOMPLETE"
	if len(results) > 0 && passCount == len(results) {
		overall = "PASSED"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Lab Completion Receipt — `%s`\n\n", labID)
	fmt.Fprintf(&b, "- **Lab Title:** %s\n", labTitle)
	fmt.Fprintf(&b, "- **Project ID:** `%s`\n", projectID)
	fmt.Fprintf(&b, "- **Primary Region:** `%s`\n", region)
	fmt.Fprintf(&b, "- **Verified At (UTC):** `%s`\n", nowUTC.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Verified At (Local):** `%s`\n", nowLocal.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Overall Status:** **%s** (%d/%d checks passed)\n\n", overall, passCount, len(results))

	b.WriteString("## Automated Verification Checks\n\n")
	b.WriteString("| Check ID | Check | Status | Details |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, r := range results {
		badge := "FAIL"
		if r.Passed {
			badge = "PASS"
		}
		safeDetail := strings.ReplaceAll(strings.ReplaceAll(r.Detail, "\n", " "), "|", "\\|")
		fmt.Fprintf(&b, "| `%s` | %s | **%s** | %s |\n", r.CheckID, r.Title, badge, safeDetail)
	}

	hasFailedHints := false
	for _, r := range results {
		if !r.Passed && r.Hint != "" {
			if !hasFailedHints {
				b.WriteString("\n## Diagnostic Nudges for Remaining Checks\n\n")
				hasFailedHints = true
			}
			fmt.Fprintf(&b, "- **`%s` (%s):** %s\n", r.CheckID, r.Title, r.Hint)
		}
	}

	if len(screenshots) > 0 {
		b.WriteString("\n## Optional Console Screenshot Checklist\n\n")
		b.WriteString("Save screenshots into `evidence/` using the filenames below to retain visual Console proof:\n\n")
		for _, s := range screenshots {
			mark := " "
			if _, err := os.Stat(filepath.Join(filepath.Dir(receiptPath), s.Filename)); err == nil {
				mark = "x"
			}
			fmt.Fprintf(&b, "- [%s] `evidence/%s` — *%s*: %s\n", mark, s.Filename, s.ConsolePath, s.WhatToCapture)
		}
	}

	b.WriteString("\n## Cost-Safe Teardown Next Steps\n\n")
	b.WriteString("```bash\n")
	b.WriteString("cd terraform && terraform destroy\n")
	b.WriteString("cd .. && go run ./cmd/verify --destroy-check\n")
	b.WriteString("go run ../cmd/audit-orphans\n")
	b.WriteString("```\n")

	return os.WriteFile(receiptPath, []byte(b.String()), 0o644)
}

func AppendDestroyReceipt(receiptPath, labID, projectID string, destroyResults []CheckResult, orphanSummary string) error {
	if err := os.MkdirAll(filepath.Dir(receiptPath), 0o755); err != nil {
		return err
	}
	nowUTC := time.Now().UTC().Truncate(time.Second)
	nowLocal := nowUTC.Local()

	allClean := len(destroyResults) > 0
	for _, r := range destroyResults {
		if !r.Passed {
			allClean = false
			break
		}
	}
	status := "TEARDOWN INCOMPLETE"
	if allClean {
		status = "CLEAN TEARDOWN VERIFIED"
	}

	var b strings.Builder
	if existing, err := os.ReadFile(receiptPath); err == nil && len(strings.TrimSpace(string(existing))) > 0 {
		b.WriteString(strings.TrimRight(string(existing), "\n"))
		b.WriteString("\n\n---\n\n")
	} else {
		fmt.Fprintf(&b, "# Lab Teardown Receipt — `%s`\n\n", labID)
	}

	b.WriteString("## Teardown & Orphan Audit Verification\n\n")
	fmt.Fprintf(&b, "- **Project ID:** `%s`\n", projectID)
	fmt.Fprintf(&b, "- **Checked At (UTC):** `%s`\n", nowUTC.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Checked At (Local):** `%s`\n", nowLocal.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Teardown Status:** **%s**\n", status)
	fmt.Fprintf(&b, "- **Orphan Audit Summary:** %s\n\n", orphanSummary)

	b.WriteString("| Check ID | Resource Teardown Check | Status | Details |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, r := range destroyResults {
		badge := "LINGERING"
		if r.Passed {
			badge = "CLEAN"
		}
		safeDetail := strings.ReplaceAll(strings.ReplaceAll(r.Detail, "\n", " "), "|", "\\|")
		fmt.Fprintf(&b, "| `%s` | %s | **%s** | %s |\n", r.CheckID, r.Title, badge, safeDetail)
	}

	return os.WriteFile(receiptPath, []byte(b.String()), 0o644)
}

type OrphanAuditorFunc func(r Runner, projectID string, regions []string) (orphanCount int, categoriesChecked int)

type LabVerifierConfig struct {
	LabDir           string
	LabID            string
	LabTitle         string
	Screenshots      []ScreenshotPrompt
	Runner           Runner
	OrphanAuditor    OrphanAuditorFunc
	RunLiveChecks    func(r Runner, projectID, region, zone, secondaryRegion string, tfOut map[string]string) []CheckResult
	RunDestroyChecks func(r Runner, projectID, region, zone, secondaryRegion string) []CheckResult
}

func ExecuteLabVerification(cfg LabVerifierConfig, args []string) int {
	r := cfg.Runner
	if r == nil {
		r = ExecRunner{}
	}

	fs := flag.NewFlagSet(cfg.LabID, flag.ContinueOnError)
	projectFlag := fs.String("project", "", "Target GCP Project ID")
	regionFlag := fs.String("region", "", "Primary GCP region")
	zoneFlag := fs.String("zone", "", "Primary GCP zone")
	secondaryFlag := fs.String("secondary-region", "", "Secondary GCP region")
	destroyCheck := fs.Bool("destroy-check", false, "Verify clean teardown and append proof to evidence/receipt.md")
	skipOrphan := fs.Bool("skip-orphan-audit", false, "Skip project-wide orphan audit during --destroy-check")
	receiptFlag := fs.String("receipt-path", "", "Override path to evidence/receipt.md")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	projectID, err := ResolveProjectID(r, *projectFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		return 2
	}
	region := ResolveRegion(*regionFlag, "us-central1")
	zone := ResolveZone(*zoneFlag, "us-central1-a")
	secondary := ResolveSecondaryRegion(*secondaryFlag, "us-east1")

	labDir := cfg.LabDir
	if labDir == "" {
		labDir, _ = os.Getwd()
	}
	receiptPath := *receiptFlag
	if receiptPath == "" {
		receiptPath = filepath.Join(labDir, "evidence", "receipt.md")
	}

	if *destroyCheck {
		fmt.Printf("=== [%s] Running post-destroy teardown checks in project '%s' ===\n", cfg.LabID, projectID)
		results := cfg.RunDestroyChecks(r, projectID, region, zone, secondary)

		orphanSummary := "Skipped (--skip-orphan-audit)"
		if !*skipOrphan && cfg.OrphanAuditor != nil {
			orphanCount, checked := cfg.OrphanAuditor(r, projectID, []string{region, secondary})
			if orphanCount == 0 {
				orphanSummary = fmt.Sprintf("0 orphaned ace-labs resources across %d checked categories.", checked)
			} else {
				orphanSummary = fmt.Sprintf("%d lingering resource(s) detected across project.", orphanCount)
			}
			results = append(results, CheckResult{
				CheckID: "orphan-audit",
				Title:   "Project-wide orphan resource audit",
				Passed:  orphanCount == 0,
				Detail:  orphanSummary,
				Hint:    "Run `go run ../_shared/cmd/audit-orphans` to inspect lingering resources.",
			})
		}

		allClean := true
		for _, res := range results {
			icon := "[CLEAN]"
			if !res.Passed {
				icon = "[LINGERING]"
				allClean = false
			}
			fmt.Printf("  %s %s: %s — %s\n", icon, res.CheckID, res.Title, res.Detail)
		}
		if err := AppendDestroyReceipt(receiptPath, cfg.LabID, projectID, results, orphanSummary); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR writing receipt: %v\n", err)
			return 1
		}
		fmt.Printf("\nUpdated teardown receipt: %s\n", receiptPath)
		if allClean {
			return 0
		}
		return 1
	}

	fmt.Printf("=== [%s] Verifying '%s' in project '%s' (%s) ===\n", cfg.LabID, cfg.LabTitle, projectID, region)
	tfOut := LoadTerraformOutputs(r, filepath.Join(labDir, "terraform"))
	results := cfg.RunLiveChecks(r, projectID, region, zone, secondary, tfOut)

	allPassed := len(results) > 0
	for _, res := range results {
		icon := "[PASS]"
		if !res.Passed {
			icon = "[FAIL]"
			allPassed = false
		}
		fmt.Printf("  %s %s: %s — %s\n", icon, res.CheckID, res.Title, res.Detail)
		if !res.Passed && res.Hint != "" {
			fmt.Printf("         Hint: %s\n", res.Hint)
		}
	}

	if err := WriteReceipt(receiptPath, cfg.LabID, cfg.LabTitle, projectID, region, results, cfg.Screenshots); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR writing receipt: %v\n", err)
		return 1
	}
	fmt.Printf("\nReceipt written to: %s\n", receiptPath)

	if allPassed {
		if len(cfg.Screenshots) > 0 {
			fmt.Println("\nOptional Console Screenshots (save under evidence/ before tearing down):")
			for _, s := range cfg.Screenshots {
				fmt.Printf("  - evidence/%s: %s (%s)\n", s.Filename, s.ConsolePath, s.WhatToCapture)
			}
		}
		fmt.Println("\nAll checks PASSED! Remember to tear down resources immediately when finished:")
		fmt.Println("  cd terraform && terraform destroy")
		return 0
	}

	fmt.Println("\nVerification INCOMPLETE — resolve the failed checks above and re-run `go run ./cmd/verify`.")
	return 1
}

func AsSlice(v any) []map[string]any {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, elem := range arr {
		if m, ok := elem.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func AsMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func StrField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func FindByPrefix(items []map[string]any, prefix string) map[string]any {
	for _, item := range items {
		name := StrField(item, "name")
		if name == "" {
			name = StrField(AsMap(item["metadata"]), "name")
		}
		parts := strings.Split(strings.TrimRight(name, "/"), "/")
		short := parts[len(parts)-1]
		if strings.HasPrefix(short, prefix) {
			return item
		}
	}
	return nil
}

func PolicyHasRole(policy any, role string, memberSubstr string) bool {
	m := AsMap(policy)
	bindings := AsSlice(m["bindings"])
	for _, b := range bindings {
		if StrField(b, "role") != role {
			continue
		}
		if memberSubstr == "" {
			return true
		}
		members, _ := b["members"].([]any)
		for _, rawM := range members {
			if strings.Contains(fmt.Sprint(rawM), memberSubstr) {
				return true
			}
		}
	}
	return false
}
