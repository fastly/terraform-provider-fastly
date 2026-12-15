resource "fastly_ai_runtime_control_provider_connection" "vertex" {
  name                  = "vertex"
  auth_type             = "gcp-iam"
  region                = "us-central1"
  pool_id               = "fastly-pool"
  workload_provider_id  = "fastly-provider"
  service_account_email = "arc@example-project.iam.gserviceaccount.com"
  project_id            = "example-project"
  project_number        = "123456789012"
  models = [
    "claude-sonnet-4@20250514",
  ]
}
