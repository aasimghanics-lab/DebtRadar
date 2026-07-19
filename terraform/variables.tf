variable "project_id" {
  description = "GCP project ID to deploy into"
  type        = string
}

variable "region" {
  description = "GCP region for Cloud Run services"
  type        = string
  default     = "us-central1"
}

variable "artifact_registry" {
  description = "Artifact Registry path, e.g. us-central1-docker.pkg.dev/PROJECT/debtradar"
  type        = string
}

variable "image_tag" {
  description = "Container image tag to deploy (typically the git SHA from CI)"
  type        = string
  default     = "latest"
}

variable "min_instances" {
  description = "Minimum Cloud Run instances for the backend (0 allows scale-to-zero)"
  type        = number
  default     = 0
}

variable "max_instances" {
  description = "Maximum Cloud Run instances for the backend"
  type        = number
  default     = 5
}
