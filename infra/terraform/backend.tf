# Estado remoto no GCS, necessário para o deploy pelo GitHub Actions.
# Migração única do estado local:
#   terraform init -migrate-state -backend-config="bucket=<bucket>" -backend-config="prefix=docuform/state"
terraform {
  backend "gcs" {}
}
