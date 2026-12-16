resource "fastly_ai_runtime_control_provider_connection" "bedrock" {
  name              = "bedrock"
  auth_type         = "aws-iam"
  region            = "us-east-1"
  customer_role_arn = "arn:aws:iam::123456789012:role/FastlyBedrockAccess"
  models = [
    "anthropic.claude-sonnet-4-20250514-v1:0",
  ]
}
