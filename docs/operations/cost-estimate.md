# Docuform hosting cost estimate

Checked 2026-09-29 against the providers' published pricing and product documentation. Prices below are USD estimates before tax, currency conversion, and any account-specific discounts. Recheck provider consoles before enabling billing: pricing and free-plan limits can change.

## Planned footprint

The deployment wizard creates a dedicated GCP project and uses Cloud Run in `southamerica-east1` (São Paulo), plus a new Neon project in `sa-east-1` (AWS São Paulo). It deploys:

- `docuform`: request-based Cloud Run, 1 vCPU, 512 MiB, concurrency 20, minimum 0, maximum 3 instances.
- `docuform-gotenberg`: request-based Cloud Run, 1 vCPU, 1 GiB, concurrency 1, minimum 0, maximum 3 instances; only the app's service account can invoke it.
- A one-task Cloud Run migration job, run on initial deploy and when needed.
- Three Docuform secrets and one regional Artifact Registry repository. The app and Gotenberg are in the same GCP region; the app streams PDFs to users rather than saving them to GCS.

## Expected monthly spend

With no traffic, Cloud Run's request-based services scale to zero and have no idle instance charge. A quiet Neon Free project can also suspend its compute. In this state, the expected ongoing bill is **$0 or very close to it**: occasional rebuilds, retained container images, and Cloud Build source archives are the main small residuals. There is no guaranteed all-in $0 bill because GCP's always-free allowances are shared with the existing Feedbacko billing account, and its current usage is unknown.

For a low-traffic illustration, the table assumes the app receives 10,000 requests/month averaging 200 ms each and Gotenberg generates 100 PDFs/month taking 30 seconds each. App requests are conservatively treated as non-overlapping; concurrency can reduce the app's billed time. The Gotenberg service has concurrency 1, so each conversion occupies its instance for its processing time.

| Workload | Cloud Run compute + request estimate before free tier |
| --- | ---: |
| App: 10,000 × 0.2 sec, 1 vCPU + 0.5 GiB | about $0.075 |
| Gotenberg: 100 × 30 sec, 1 vCPU + 1 GiB | about $0.11 |
| **Combined example** | **about $0.19** |

A busier illustration of 1,000 conversions/month at 60 seconds each costs about **$2.23 gross** for Gotenberg compute and request charges, before any free-tier credit and before Internet egress. Those are examples, not a usage forecast. Real PDF time varies with document complexity, and cold starts add some billable time.

For a continuous-load stress case, if all three app instances and all three Gotenberg instances were request-active for a full 730-hour month, their CPU and memory alone would be about **$571/month** at the planning rates: about $279 for the app and $292 for Gotenberg. Add $0.40 per million requests and about $0.19 per GiB of South America Internet egress. This is not the expected low-traffic bill; it shows that `max=3` limits parallel instances, not cumulative spend.

The Cloud Run pricing page lists request-based active rates of $0.000024/vCPU-second, $0.0000025/GiB-second and $0.40/million requests, and classifies São Paulo as Tier 2. For planning, the examples above apply a 1.4 regional multiplier to the CPU and memory rates ($0.0000336 and $0.0000035 respectively); the published page's rendered regional table does not expose the selected São Paulo unit prices as static text, so treat these totals as estimates and verify with the [Google Cloud pricing calculator](https://cloud.google.com/products/calculator) before provisioning. [Cloud Run pricing](https://cloud.google.com/run/pricing)

## Cost components and limits

| Component | Published price / free allowance | Docuform exposure |
| --- | --- | --- |
| Cloud Run services | Free monthly allowance: 180,000 vCPU-seconds, 360,000 GiB-seconds and 2 million requests. It is aggregated across projects on a billing account and based on Tier 1 prices. Request-based services bill startup/shutdown and active request time; minimum instances add idle charges. | Both services have minimum instances set to zero. App-to-Gotenberg traffic in the same GCP region has no data-transfer charge. The free allowance may already be consumed by Feedbacko. `--max=3` limits simultaneous instances, not cumulative monthly spend. [Pricing](https://cloud.google.com/run/pricing) |
| Public network egress | Cloud Run uses Premium Tier. Outbound data from São Paulo to South America is $0.19/GiB for the first 1,024 GiB/month/account; the 1 GiB free egress allowance is only for North America. Ingress is free. | PDF downloads and other responses to Brazilian users are metered. Traffic from the app to Neon is also outbound to another provider. Budget roughly $0.19 per GiB sent to South America (1 GiB ≈ $0.19; 10 GiB ≈ $1.90). [VPC/network pricing](https://cloud.google.com/vpc/pricing) |
| Neon Postgres | Current plan docs list Free as 100 CU-hours/project/month, 0.5 GB database storage/project, 10 branches, and 5 GB/month public egress. Launch is usage based with no minimum: $0.106/CU-hour, $0.35/GB-month storage, 500 GB/month egress then $0.10/GB, and 10 branches. Instant restore history on paid plans is $0.20/GB-month. | One Docuform project in `sa-east-1` should fit Free at low usage. If Free compute or egress is exhausted, Neon suspends compute until the monthly reset or upgrade; it does not bill Free-plan overages. Example Launch scenario: 0.25 CU running continuously for 730 hours uses 182.5 CU-hours: about $19.35 compute, plus about $0.18 for 0.5 GB storage, before any restore-history charge. Actual usage should be much lower if it autosuspends. [Neon plan limits and rates](https://github.com/neondatabase/website/blob/main/content/docs/introduction/plans.md), [scale-to-zero behavior](https://neon.com/blog/building-patterns-unlocked-by-scale-to-zero), [São Paulo region](https://neon.com/demos/regional-latency) |
| Cloud Build | 2,500 build-minutes/month/account free for the default-pool `e2-standard-2` machine; beyond that, $0.006/minute. Queue time is not billed. | Initial deploy and occasional rebuilds should sit far below the free allowance. A 10-minute build beyond the allowance is about $0.06. [Pricing](https://cloud.google.com/build/pricing) |
| Artifact Registry | First 0.5 GiB-month/account free; then $0.000136986/GiB-hour (about $0.10/GiB-month). Same-region transfer to Cloud Run is free. | Only the Docuform API image is stored here; Gotenberg is pulled from Docker Hub. The wizard tags each API image with a timestamp and does not delete old tags, so storage can accumulate. Keep a few recent tags or configure cleanup. The free allowance is shared across the billing account. [Pricing](https://cloud.google.com/artifact-registry/pricing) |
| Cloud Build source bucket (GCS) | São Paulo Standard storage is about $0.02/GiB-month, plus operation charges. | Terraform creates a private Docuform source bucket; uploaded archives expire after seven days. Builds explicitly use this bucket instead of accumulating archives in the default Cloud Build bucket. [Build submit behavior](https://docs.cloud.google.com/build/docs/running-builds/submit-build-via-cli-api), [Storage pricing](https://cloud.google.com/storage/pricing) |
| Secret Manager | First 6 active secret versions and first 10,000 access operations/month free/account; then about $0.06 per active version-month and $0.03 per 10,000 accesses. | Three initial secret versions should be free unless Feedbacko has consumed the billing-account allowance. Frequent container starts perform secret accesses; at low traffic this should be modest. [Pricing](https://cloud.google.com/secret-manager/pricing) |
| Cloud Logging | First 50 GiB/project/month free; then $0.50/GiB ingested. Default retention is 30 days; longer retention costs $0.01/GiB-month. | Cloud Run request and application logs are the likely source. Normal low traffic should stay well under 50 GiB. Avoid exporting duplicate logs or setting long retention without need. [Pricing](https://cloud.google.com/products/observability/pricing) |
| Migration job | Cloud Run jobs bill for task lifetime with a 1-minute minimum. | A one-task migration is a small one-time amount, usually cents or less at the configured 1 vCPU/512 MiB; repeated deploys only add cost when the job is run. It also draws on the billing account's Cloud Run free allowance. [Cloud Run pricing](https://cloud.google.com/run/pricing) |

## Other possible charges and controls

- Cloud project creation, enabling APIs, IAM bindings, service accounts, and the default `run.app` host do not themselves create a fixed monthly compute charge. This plan does not add Cloud SQL, Compute Engine, GKE, a load balancer, Cloud NAT, a VPC connector, custom domain, or persistent PDF storage.
- GCP free allowances and several product free tiers are shared with other projects on the same billing account. A separate Docuform project keeps resources and project-level billing attribution separate, but does not isolate those shared free allowances or create a separate invoice.
- GCP's standard budget alerts send notifications; they do **not** cap spend. Neon offers paid-plan spending notifications, but Free plan has enforced resource limits that suspend compute when exhausted. [GCP budget alerts](https://docs.cloud.google.com/billing/docs/how-to/budgets), [Neon spending limits](https://github.com/neondatabase/website/blob/main/content/docs/introduction/plans.md)
- Invoice currency and Brazilian taxes depend on the billing account. The estimates above are USD list-price calculations and exclude those adjustments.

## Pricing uncertainties to resolve before deployment

1. Check the active billing account's remaining Cloud Run, Artifact Registry, Cloud Build, and Secret Manager free allowances; they may be partially or fully used by Feedbacko.
2. Recalculate Cloud Run active CPU/memory for `southamerica-east1` with the pricing calculator. The estimates above use the published Tier 1 active rates multiplied by 1.4 as a Tier 2 planning assumption.
3. Confirm Neon plan selection and the São Paulo region in the Neon Console. The current docs list the limits and rates above; the console is the source of truth for this account's usage and spending notifications.
4. Measure average rendered PDF duration/size after a smoke test; duration drives Cloud Run compute, while response size drives GCP egress.
