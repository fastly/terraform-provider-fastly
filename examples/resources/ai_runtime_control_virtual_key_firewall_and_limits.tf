resource "fastly_ai_runtime_control_virtual_key" "demo" {
  name          = "prod website chatbot"
  provider_name = "Anthropic"

  # Block requests that AI Firewall flags as a violation.
  security_enabled = true
  security_action  = "block"

  # Omit either limit for no limit.
  rpm_limit = 60
  tpm_limit = 100000

  spend_limit_enabled = true
}
