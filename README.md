# Docuform

Docuform is a React document-template editor with a Go API and Gotenberg-backed PDF generation.

## Local development

Requirements: Docker Compose, Go 1.25+, Node.js 22+, and pnpm 10.11+.

```sh
docker compose up --build
```

In a second terminal:

```sh
cd web
pnpm install --frozen-lockfile
pnpm dev
```

Open <http://localhost:3000>. Public signup is closed by default. Create a local account with the administrative invite command documented in [access operations](docs/operations/access.md); production accounts are separate. Vite proxies `/api` to the API on port 3333. Docker Compose starts local Postgres, Gotenberg, migrations, and the API.

## Verification

```sh
cd api && go test ./... && go vet ./...
cd ../web && pnpm exec tsc --noEmit
pnpm exec eslint src/components/form/DynamicFormGenerator.tsx src/lib/auth.schema.ts src/routes/_authenticated/templates/editor.tsx src/routes/_authenticated/templates/fill.tsx vite.config.ts
pnpm build
```

The targeted lint command covers the changed frontend files. The current repository-wide `eslint .` run still reports pre-existing lint and typed-parser errors outside these files. The production build also reports a 1.1 MB JavaScript chunk; splitting the editor into lazy-loaded chunks is a performance follow-up.

## Isolated production deployment

Live app: https://docuform-hxd76vntpa-rj.a.run.app. Deployment details and follow-ups: [production status](docs/operations/deployment-status.md).

Run [`scripts/docuform-deploy-wizard.sh`](scripts/docuform-deploy-wizard.sh) from the repository root with Terraform, the Google Cloud CLI, `curl`, and OpenSSL installed. It uses the active Google account and Application Default Credentials. The wizard follows these four stages:

1. Create a new GCP project and link its billing account.
2. Create a separate Neon project in AWS São Paulo (`sa-east-1`) and capture its pooled TLS URL plus the direct URL for migrations.
3. Add the Neon URLs and generated JWT key directly to Secret Manager; Terraform creates only Docuform service identities and least-privilege IAM.
4. Build the image, use Terraform to deploy private Gotenberg and the migration job, run migrations, deploy the public app, and run HTTP plus browser PDF smoke checks.

The wizard refuses project ID `feedback-507800`. It reads that project's billing account ID, then changes only the new Docuform project. Terraform state is local under `infra/terraform`, ignored by Git, and contains no secret payloads; keep the state with this checkout and do not reuse Feedbacko's GCS backend or state. The wizard stores deployment references in the ignored root `.env` and uploads credentials directly to Secret Manager. When using the Neon CLI, `.env` also contains its managed connection URLs; keep this file private. Secret payloads use a user-managed replica in `southamerica-east1`. Cloud Run, Artifact Registry, Cloud Build, and GCP Secret Manager are in São Paulo; Neon is in AWS São Paulo. The app and Gotenberg scale to zero and are capped at three instances. Billing is attached to the existing account, so create a project-filtered budget alert after setup; budget alerts notify but do not cap spend.

The public `docuform` Cloud Run service serves both React and `/api` on one origin. `docuform-gotenberg` requires Cloud Run IAM invocation; its service-level `roles/run.invoker` binding is granted to the dedicated Docuform API identity, with no `allUsers` grant. The migration job uses the same immutable image built for the app and a separate direct PostgreSQL connection secret; the app uses pooling.

After the wizard's HTTP smoke checks, use a private administrative invitation for a temporary test account, create a simple template, generate a PDF, and verify the downloaded document opens. Remove the test account afterward. Do not reopen public signup for verification. Gotenberg's Cloud Run image is configured to use Cloud Run's `PORT` and Gotenberg recommends at least 1 GiB for this image. See [Gotenberg's Cloud Run installation notes](https://gotenberg.dev/docs/getting-started/installation), [Cloud Run service-to-service authentication](https://docs.cloud.google.com/run/docs/authenticating/service-to-service), [Cloud Run jobs](https://cloud.google.com/run/docs/create-jobs), [Neon connection pooling](https://neon.com/blog/pgbouncer-the-one-with-prepared-statements), and [Neon's São Paulo region listing](https://neon.com/demos/regional-latency).

The first request after scale-to-zero can be slower, and Neon may also need to wake its compute after inactivity. Review current Neon plan quotas and GCP usage after launch.

## Neon CLI configuration

This checkout uses a separate pnpm package at the repository root for Neon infrastructure tooling. `neon.ts` contains the requested empty policy; the Go API continues to manage application authentication and schema migrations.

```sh
pnpm add -g neon@latest
neon login
neon skills -y --agent codex
neon mcp -y --project --oauth --agent codex --project-id curly-mode-42269040
neon link --project-id curly-mode-42269040 --branch production -y
pnpm install --frozen-lockfile
neon deploy
chmod 600 .env
```

The linked project is `docuform`, in AWS São Paulo (`aws-sa-east-1`). Unlike the deployment wizard's hidden prompts, Neon CLI's `link` and `deploy` commands write pooled and direct connection URLs to the ignored root `.env`. These values are excluded from Git, Docker, and Cloud Build uploads. Production uses separate Secret Manager values for the app's pooled URL and the migration job's direct URL. MCP is scoped to this Neon project and uses OAuth without a project API key.

## Access and product roadmap

Public signup is closed. Only explicitly selected users receive time-limited pilot grants. Read-only access preserves templates after a grant expires; writes and PDF conversion require active access. See [access operations](docs/operations/access.md), the [iteration backlog](docs/backlog.md), and the [detailed roadmap](docs/development-plan.md). Payments and document imports are not yet enabled.
