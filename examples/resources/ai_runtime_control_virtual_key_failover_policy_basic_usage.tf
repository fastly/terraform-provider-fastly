resource "fastly_ai_runtime_control_virtual_key_failover_policy" "demo" {
  key_id = fastly_ai_runtime_control_virtual_key.demo.id

  # The first target is the primary connection; the rest are tried in order.
  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.primary.id
  }
  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.fallback.id
  }

  # All triggers default to true. Only fail over on timeouts here.
  rate_limit_429_enabled   = false
  server_error_5xx_enabled = false
}
