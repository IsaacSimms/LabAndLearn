# GCP ACE Decision-Matrix Consolidation Drills

Focused, high-ROI study loops targeting the **exact service-selection boundaries, edge-case rules, and CLI flags** that separate passing from failing on the Google Cloud Associate Cloud Engineer (ACE) exam.

Every subdirectory pairs two files:
- **`decision-matrix.md`** — Visual Mermaid decision trees, side-by-side comparison tables, exam trigger words, "Don't Confuse These" trap contrasts, and high-signal `gcloud`/`kubectl`/`bq` patterns.
- **`drill.md`** — Closed-book 3-stage active recall drill (**Stage 1:** Blank-Page Matrix Recall, **Stage 2:** One-Constraint Flip Pairs, **Stage 3:** ACE-Style Tie-Breaker MCQs) with zero scenario overlap against the four full practice exams in [docs/misc/](../).

---

## How to Run the Study Loop

```mermaid
flowchart LR
    S1["1. Study decision-matrix.md (10 min)"] --> S2["2. Close matrix & run drill.md Stages 1-3 (25 min)"]
    S2 --> S3["3. Grade cold & log misses in WrongAnswerLog.md"]
    S3 --> S4{"Score >= 85% across all 3 stages?"}
    S4 -->|No| S1
    S4 -->|Yes| S5["4. Run Folder 06 Mixed Interleaved Drill cold"]
    S5 --> S6{"Score >= 26/30 without topic hints?"}
    S6 -->|No| S7["Re-drill only weak folders from Scorecard"]
    S7 --> S1
    S6 -->|Yes| S8["Ready for full 50-Q timed exam simulation"]
```

---

## Consolidation Folders

| Folder | Exam Blueprint Focus | Visual Guide | Closed-Book Drill | Items | Target Bar |
| :--- | :--- | :--- | :--- | :---: | :---: |
| **01 — Databases & Storage** | Sections 2.1 (VM storage), 2.2 & 3.2 | [decision-matrix.md](./01-databases-and-storage/decision-matrix.md) | [drill.md](./01-databases-and-storage/drill.md) | 36 | `>= 32 / 36` |
| **02 — Networking & Load Balancing** | Sections 2.3 & 3.3 | [decision-matrix.md](./02-networking-and-lb/decision-matrix.md) | [drill.md](./02-networking-and-lb/drill.md) | 36 | `>= 32 / 36` |
| **03 — IAM, Org & Billing** | Sections 1.1, 1.2, 4.1 & 4.2 | [decision-matrix.md](./03-iam-org-and-billing/decision-matrix.md) | [drill.md](./03-iam-org-and-billing/drill.md) | 36 | `>= 32 / 36` |
| **04 — Compute, GKE & IaC** | Sections 2.1, 2.4 & 3.1 | [decision-matrix.md](./04-compute-and-gke/decision-matrix.md) | [drill.md](./04-compute-and-gke/drill.md) | 36 | `>= 32 / 36` |
| **05 — Observability & Diagnostics** | Section 3.4 | [decision-matrix.md](./05-observability-and-diagnostics/decision-matrix.md) | [drill.md](./05-observability-and-diagnostics/drill.md) | 36 | `>= 32 / 36` |
| **06 — Mixed Interleaved Drill** | All 4 Sections + Cross-Domain Collisions | [decision-matrix.md](./06-mixed-interleaved-drill/decision-matrix.md) | [drill.md](./06-mixed-interleaved-drill/drill.md) | 30 | `>= 26 / 30` |

**Total:** 23 Mermaid decision trees + 210 fresh consolidation drill items grounded in [ACE-Exam-Guide.md](../../../ACE-Exam-Guide.md) and [docs/research/](../../research/).
