variable "project_id" {
  description = "Existing, isolated GCP project created for Docuform."
  type        = string

  validation {
    condition     = var.project_id != "feedback-507800" && can(regex("^[a-z][a-z0-9-]{4,28}[a-z0-9]$", var.project_id))
    error_message = "Use a valid, dedicated Docuform project ID; Feedbacko's feedback-507800 project is refused."
  }
}

variable "region" {
  description = "GCP region for Docuform runtime and Artifact Registry."
  type        = string
  default     = "southamerica-east1"
}

variable "gotenberg_image" {
  description = "Official Cloud Run optimized Chromium image."
  type        = string
  default     = "gotenberg/gotenberg:8-chromium-cloudrun"
}

variable "app_image" {
  description = "Immutable Docuform image URI in this project's Artifact Registry."
  type        = string
  default     = ""
}

variable "deploy_gotenberg" {
  description = "Create the private Gotenberg Cloud Run service."
  type        = bool
  default     = false
}

variable "deploy_migration" {
  description = "Create the one-task migration Cloud Run job after the app image and DB secret exist."
  type        = bool
  default     = false
}

variable "deploy_app" {
  description = "Create the public combined React and Go Cloud Run service after migrations succeed."
  type        = bool
  default     = false
}

variable "signup_enabled" {
  description = "Allow public signup. Keep false until the commercial launch checks pass."
  type        = bool
  default     = false
}

variable "max_instances" {
  description = "Maximum instances for each Cloud Run service."
  type        = number
  default     = 3

  validation {
    condition     = var.max_instances >= 1 && var.max_instances <= 10
    error_message = "max_instances must be between 1 and 10."
  }
}

variable "migration_image" {
  type        = string
  default     = ""
  description = "Deploy migrations before promoting the matching application image."
}
variable "app_url" {
  type    = string
  default = "https://docuform-hxd76vntpa-rj.a.run.app"
}
variable "conversions_enabled" {
  type        = bool
  default     = true
  description = "Emergency switch to stop all document conversions."
}
