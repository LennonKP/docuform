# Docuform GCP infrastructure

This Terraform root manages only resources inside a dedicated Docuform GCP project. It has its own local state and does not use the Feedbacko Terraform backend or state.

The deployment wizard bootstraps the project and links the billing account already attached to `feedback-507800` after a read-only lookup. The rest of the GCP infrastructure is Terraform-managed: enabled APIs, Artifact Registry, service accounts, regional Secret Manager metadata and IAM, private Gotenberg, the migration job, and the public app.

Cloud Build uses the dedicated `docuform-build` identity: read access to a private source bucket, write access to the Docuform image repository, and logging permissions. Source archives expire after seven days. Builds use `cloudbuild.yaml` with Cloud Logging; `.gcloudignore` excludes secrets, Terraform state, dependencies, and generated output from uploads.

Gotenberg disables JavaScript and rejects requests to private IP addresses. The application only needs static HTML conversion, with public Google Fonts resources permitted.

## Authentication and state

Terraform uses Google Application Default Credentials. The wizard checks the active `gcloud` account and ADC before making changes. If ADC is not available, run `gcloud auth application-default login` with the account authorized to create and configure the new project.

Terraform uses local state under this directory to avoid creating a second state bucket and its extra resource. The state contains resource metadata and image URLs, but no Neon URL or JWT payload. It is ignored by Git; keep the checkout and state file intact between deployments. Do not point this root at Feedbacko's GCS backend, and do not run `terraform destroy` as a cleanup shortcut. Cloud Run services and the migration job also have deletion protection enabled.

## Deployment order

Run `scripts/docuform-deploy-wizard.sh` from the repository root. It performs these steps in order:

1. Create a new project, attach the existing billing account, and apply Terraform's foundation resources.
2. Guide creation of a Docuform-only Neon project in São Paulo, then send its pooled TLS URL and direct migration URL to separate Secret Manager secrets.
3. Create the JWT secret version and apply least-privilege IAM through Terraform.
4. Build one immutable app image, deploy private Gotenberg and the migration job, run migrations, then deploy the public app and smoke-check it.

Terraform manages Secret Manager secret metadata and access policies only. The wizard adds secret values with `gcloud secrets versions add`, keeping them out of `.tfvars`, Terraform plans, and Terraform state.

The root is staged so the app cannot be deployed before the migration job runs. Gotenberg accepts Cloud Run IAM invocations from only the API service account. The app identity can read the database and JWT secrets; the migration identity can read only the direct migration database secret.

See [`docs/operations/cost-estimate.md`](../../docs/operations/cost-estimate.md) for the low-traffic cost assumptions. Configure a budget alert filtered to the Docuform project after deployment; budget alerts notify but do not stop spend.
