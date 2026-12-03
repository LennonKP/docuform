resource "google_cloud_run_v2_service" "gotenberg" {
  count = var.deploy_gotenberg ? 1 : 0

  project             = var.project_id
  name                = "docuform-gotenberg"
  location            = var.region
  deletion_protection = true
  ingress             = "INGRESS_TRAFFIC_ALL"

  template {
    service_account                  = google_service_account.gotenberg.email
    timeout                          = "180s"
    max_instance_request_concurrency = 1

    scaling {
      min_instance_count = 0
      max_instance_count = var.max_instances
    }

    containers {
      image = var.gotenberg_image

      env {
        name  = "CHROMIUM_DENY_PRIVATE_IPS"
        value = "true"
      }
      env {
        name  = "CHROMIUM_DISABLE_JAVASCRIPT"
        value = "true"
      }

      ports {
        container_port = 8080
      }

      resources {
        cpu_idle          = true
        startup_cpu_boost = true
        limits = {
          cpu    = "1"
          memory = "1Gi"
        }
      }
    }
  }

  depends_on = [google_project_service.required]
}

resource "google_cloud_run_v2_service_iam_member" "gotenberg_invoker" {
  count = var.deploy_gotenberg ? 1 : 0

  project  = var.project_id
  location = google_cloud_run_v2_service.gotenberg[0].location
  name     = google_cloud_run_v2_service.gotenberg[0].name
  role     = "roles/run.invoker"
  member   = "serviceAccount:${google_service_account.api.email}"
}

resource "google_cloud_run_v2_job" "migrate" {
  count = var.deploy_migration ? 1 : 0

  project             = var.project_id
  name                = "docuform-migrate"
  location            = var.region
  deletion_protection = true

  template {
    task_count  = 1
    parallelism = 1

    template {
      service_account = google_service_account.migrate.email
      timeout         = "300s"
      max_retries     = 0

      containers {
        image   = var.migration_image != "" ? var.migration_image : var.app_image
        command = ["/app/migrate"]

        resources {
          limits = {
            cpu    = "1"
            memory = "512Mi"
          }
        }

        env {
          name  = "GO_ENV"
          value = "production"
        }
        env {
          name = "DATABASE_URL"
          value_source {
            secret_key_ref {
              secret  = google_secret_manager_secret.migration_database_url.secret_id
              version = "latest"
            }
          }
        }
      }
    }
  }

  depends_on = [
    google_secret_manager_secret_iam_member.migration_database,
    google_artifact_registry_repository.app,
  ]

  lifecycle {
    precondition {
      condition     = trimspace(var.app_image) != ""
      error_message = "Set app_image to the built Docuform Artifact Registry image before deploying the migration job."
    }
  }
}

resource "google_cloud_run_v2_service" "app" {
  count = var.deploy_app ? 1 : 0

  project             = var.project_id
  name                = "docuform"
  location            = var.region
  deletion_protection = true
  ingress             = "INGRESS_TRAFFIC_ALL"

  template {
    service_account                  = google_service_account.api.email
    timeout                          = "180s"
    max_instance_request_concurrency = 20

    scaling {
      min_instance_count = 0
      max_instance_count = var.max_instances
    }

    containers {
      image = var.app_image

      ports {
        container_port = 8080
      }

      resources {
        cpu_idle          = true
        startup_cpu_boost = true
        limits = {
          cpu    = "1"
          memory = "512Mi"
        }
      }

      env {
        name  = "GO_ENV"
        value = "production"
      }
      env {
        name  = "DB_MAX_CONNS"
        value = "5"
      }
      env {
        name  = "APP_URL"
        value = var.app_url
      }
      env {
        name  = "CONVERSIONS_ENABLED"
        value = tostring(var.conversions_enabled)
      }
      env {
        name  = "SIGNUP_ENABLED"
        value = tostring(var.signup_enabled)
      }
      env {
        name  = "GOTENBERG_URL"
        value = try(google_cloud_run_v2_service.gotenberg[0].uri, "")
      }
      env {
        name  = "GOTENBERG_AUDIENCE"
        value = try(google_cloud_run_v2_service.gotenberg[0].uri, "")
      }
      env {
        name = "DATABASE_URL"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.database_url.secret_id
            version = "latest"
          }
        }
      }
      env {
        name = "JWT_SECRET"
        value_source {
          secret_key_ref {
            secret  = google_secret_manager_secret.jwt_secret.secret_id
            version = "latest"
          }
        }
      }

      startup_probe {
        initial_delay_seconds = 0
        timeout_seconds       = 2
        period_seconds        = 2
        failure_threshold     = 60
        http_get {
          path = "/health"
        }
      }
    }
  }

  depends_on = [
    google_secret_manager_secret_iam_member.api_database,
    google_secret_manager_secret_iam_member.api_jwt,
    google_cloud_run_v2_service_iam_member.gotenberg_invoker,
  ]

  lifecycle {
    precondition {
      condition     = trimspace(var.app_image) != ""
      error_message = "Set app_image to the built Docuform Artifact Registry image before deploying the app."
    }
    precondition {
      condition     = var.deploy_gotenberg
      error_message = "The public app requires the private Gotenberg service to be deployed."
    }
  }
}

resource "google_cloud_run_v2_service_iam_member" "app_public" {
  count = var.deploy_app ? 1 : 0

  project  = var.project_id
  location = google_cloud_run_v2_service.app[0].location
  name     = google_cloud_run_v2_service.app[0].name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
