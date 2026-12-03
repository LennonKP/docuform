# CI/CD

Dois workflows em `.github/workflows`:

| Workflow | Quando roda | O que faz |
|---|---|---|
| `ci.yml` | Todo pull request e push em `master`/`main` | Go (gofmt, vet, testes com `-race`), migrations e teste de integração de acesso em PostgreSQL real, Vitest e build do React, build da imagem única, `terraform fmt` e `validate` |
| `deploy.yml` | Manual (Actions → **Deploy produção** → Run workflow) | Imagem com tag = SHA do commit → migrations no job `docuform-migrate` → `terraform apply` promovendo a imagem → smoke test em `/readyz` |

O deploy usa o environment `production` do GitHub, que exige aprovação manual, e autentica no GCP por Workload Identity Federation, sem chave JSON.

## Configuração única

1. Mover o estado do Terraform para o GCS. Antes ele ficava só em `infra/terraform/terraform.tfstate`:

   ```bash
   gcloud storage buckets create gs://docuform-prod-20261007-tfstate \
     --project=docuform-prod-20261007 --location=southamerica-east1 \
     --uniform-bucket-level-access --public-access-prevention
   gcloud storage buckets update gs://docuform-prod-20261007-tfstate --versioning
   terraform -chdir=infra/terraform init -migrate-state \
     -backend-config="bucket=docuform-prod-20261007-tfstate" \
     -backend-config="prefix=docuform/state"
   ```

2. Criar o pool OIDC e a conta de serviço de deploy (`infra/terraform/github.tf`). Adicione ao `terraform.tfvars`:

   ```hcl
   github_repository = "LennonKP/docuform"
   tf_state_bucket   = "docuform-prod-20261007-tfstate"
   ```

   Depois aplique apenas esses recursos com `-target`, como em `github.tf`, e leia os outputs `github_wif_provider` e `github_deployer_service_account`.

3. No GitHub, em **Settings → Environments**, crie `production` com revisor obrigatório e cadastre as variáveis:

   | Variável | Valor |
   |---|---|
   | `GCP_PROJECT_ID` | `docuform-prod-20261007` |
   | `GCP_REGION` | `southamerica-east1` |
   | `TF_STATE_BUCKET` | `docuform-prod-20261007-tfstate` |
   | `APP_URL` | URL pública do Cloud Run |
   | `SIGNUP_ENABLED` / `CONVERSIONS_ENABLED` | `false` / `true`, como no tfvars |
   | `GCP_WIF_PROVIDER`, `GCP_DEPLOYER_SA` | outputs do passo 2 |

## Publicar e reverter

- Publicar: rode **Deploy produção** com o branch, tag ou commit em `ref`.
- Reverter: rode o mesmo workflow com o commit anterior. Migrations são só de avanço, então precisam continuar compatíveis com a versão anterior.
- O `scripts/docuform-deploy-wizard.sh` continua servindo para criar o ambiente do zero. Depois do passo 1, rode-o com `TF_STATE_BUCKET=docuform-prod-20261007-tfstate` para usar o estado remoto.
