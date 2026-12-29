# Lab Completion Receipt — `lab-01-iam-sa-impersonation`

- **Lab Title:** IAM Custom Roles, Conditions & Keyless Service Account Impersonation
- **Project ID:** `is-ace-labs-dev`
- **Primary Region:** `us-central1`
- **Verified At (UTC):** `2026-12-29T05:01:10+00:00`
- **Verified At (Local):** `2026-12-28T23:01:10-06:00`
- **Overall Status:** **PASSED** (6/6 checks passed)

## Automated Verification Checks

| Check ID | Check | Status | Details |
| --- | --- | --- | --- |
| `custom-role` | Project custom IAM role provisioned | **PASS** | Role aceLab01StorageAuditor_4d0777 perms=['storage.buckets.get', 'storage.objects.list'] |
| `impersonate-reader-sa` | Keyless Token Creator granted on reader-sa | **PASS** | tokenCreator=True, zeroKeys=True |
| `impersonate-writer-sa` | Keyless Token Creator granted on writer-sa | **PASS** | tokenCreator=True, zeroKeys=True |
| `secret-iam` | Resource-scoped Secret Accessor granted to reader-sa | **PASS** | bound=True |
| `bucket-least-priv` | writer-sa downgraded to Object Creator | **PASS** | admin=False, creator=True |
| `live-iam-probe` | End-to-end ADC impersonation probe | **PASS** | failed=0 |

## Optional Console Screenshot Checklist

Save screenshots into `evidence/` using the filenames below to retain visual Console proof:

- [ ] `evidence/01-sa-permissions-tab.png` — *IAM & Admin -> Service Accounts -> ace-lab-01-reader-* -> Permissions*: Your user account granted Service Account Token Creator directly ON the service account (zero Keys tab entries).
- [ ] `evidence/02-bucket-conditional-iam.png` — *Cloud Storage -> Buckets -> ace-lab-01-iam-* -> Permissions*: reader-sa conditional Storage Object Viewer binding + writer-sa downgraded to Storage Object Creator.

## Cost-Safe Teardown Next Steps

```bash
cd terraform && terraform destroy
cd .. && ../.venv/bin/python verify.py --destroy-check
../.venv/bin/python ../_shared/audit_orphans.py
```

---

## Teardown & Orphan Audit Verification

- **Project ID:** `is-ace-labs-dev`
- **Checked At (UTC):** `2026-12-29T05:04:23+00:00`
- **Checked At (Local):** `2026-12-28T23:04:23-06:00`
- **Teardown Status:** **CLEAN TEARDOWN VERIFIED**
- **Orphan Audit Summary:** 0 orphaned ace-labs resources across 4 checked categories.

| Check ID | Resource Teardown Check | Status | Details |
| --- | --- | --- | --- |
| `destroy-sas` | Lab 01 service accounts deleted | **CLEAN** | Clean |
| `destroy-bucket` | Lab 01 GCS bucket deleted | **CLEAN** | Clean |
| `destroy-secret` | Lab 01 Secret Manager secret deleted | **CLEAN** | Clean |
| `orphan-audit` | Project-wide orphan resource audit | **CLEAN** | 0 orphaned ace-labs resources across 4 checked categories. |
