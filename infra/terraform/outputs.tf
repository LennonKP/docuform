output "project_id" {
  description = "Dedicated GCP project managed for Docuform."
  value       = data.google_project.docuform.project_id
}

output "build_service_account" {
  value = google_service_account.build.email
}

output "build_source_bucket" {
  value = google_storage_bucket.build_source.name
}

output "app_image" {
  description = "Previously built image available for resuming deployment."
  value       = var.app_image != "" ? var.app_image : null
}

output "artifact_registry_repository" {
  description = "Repository for app and migration images."
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.app.repository_id}"
}

output "gotenberg_url" {
  description = "Private Cloud Run Gotenberg URL, when deployed."
  value       = var.deploy_gotenberg ? google_cloud_run_v2_service.gotenberg[0].uri : null
}

output "app_url" {
  description = "Public Docuform Cloud Run URL, when deployed."
  value       = var.deploy_app ? google_cloud_run_v2_service.app[0].uri : null
}

output "migration_command" {
  description = "Command to run after the migration job has been created."
  value       = var.deploy_migration ? "gcloud run jobs execute docuform-migrate --region=${var.region} --project=${var.project_id} --wait" : null
}
