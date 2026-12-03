# DocuForm

DocuForm turns a document you write once into a reusable template. Add fields for information that changes between copies, such as the client name, a date, or an amount. Anyone using the template fills in a form, previews the result, and downloads a PDF.

![A filled service proposal alongside its PDF preview](docs/images/document-preview.png)

## Try it locally

Requires Node.js 22+, pnpm, Docker Compose, and Make. The Go API, PostgreSQL, and PDF renderer run in containers.

```sh
cp .env.example .env
make install
make dev
```

Open [localhost:3000](http://localhost:3000) and create a local account.

1. Create a model named **Service proposal**. Replace the initial text with a short greeting and a summary of the proposed service.
2. Use **Campo** in the editor toolbar to add a client name and a due date, then choose **Salvar e testar**.
3. Fill in the fields, check the preview, and choose **Baixar PDF**. Try a second copy with different values.

Press Ctrl+C to stop the frontend and run `make stop` to stop the API, database, and renderer. Database data persists across restarts.

## How it works

- The React and TypeScript frontend uses Tiptap for editing and TanStack Router for navigation. It builds a form from the field definitions stored in the template.
- The Go API persists templates in PostgreSQL, scopes reads and changes to the authenticated owner, and sends the filled document to Gotenberg for conversion through Chromium.
- The Compose renderer disables JavaScript and downloads and blocks requests to private IP addresses. Keep the renderer behind the API. For a deployment outside Compose, configure equivalent restrictions and set a dedicated `JWT_SECRET` and `FRONTEND_URL` on the API. Set `VITE_API_URL` if the frontend uses a separate API origin.

Run `make test` and `make build` with Go 1.25.4+ and the frontend dependencies installed.

## Deployment

Production runs on Google Cloud Run in São Paulo: one container serves the React app and the Go API, a private Gotenberg service renders PDFs, and a Cloud Run job applies migrations. Terraform in [`infra/terraform`](infra/terraform) defines the infrastructure. GitHub Actions runs the checks on every pull request and deploys on manual approval; see [CI/CD](docs/operations/ci-cd.md).
