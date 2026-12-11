package fastly

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	gofastly "github.com/fastly/go-fastly/v19/fastly"

	"github.com/fastly/terraform-provider-fastly/version"
)

// TerraformProviderProductUserAgent is included in the User-Agent header for
// any API requests made by the provider.
const TerraformProviderProductUserAgent = "terraform-provider-fastly"

// This value can be set to allow terraform output to display sensitive info.
var DisplaySensitiveFields = false

// Provider returns a *schema.Provider.
func Provider() *schema.Provider {
	DisplaySensitiveFields = os.Getenv("FASTLY_TF_DISPLAY_SENSITIVE_FIELDS") == "true"

	provider := &schema.Provider{
		Schema: map[string]*schema.Schema{
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("FASTLY_API_KEY", nil),
				Description: "Fastly API Key from https://app.fastly.com/#account",
			},
			"base_url": {
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("FASTLY_API_URL", gofastly.DefaultEndpoint),
				Description: "Fastly API URL",
			},
			"force_http2": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Set this to `true` to disable HTTP/1.x fallback mechanism that the underlying Go library will attempt upon connection to `api.fastly.com:443` by default. This may slightly improve the provider's performance and reduce unnecessary TLS handshakes. Default: `false`",
			},
			"no_auth": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Set to `true` if your configuration only consumes data sources that do not require authentication, such as `fastly_ip_ranges`",
			},
		},
		DataSourcesMap: map[string]*schema.Resource{
			"fastly_ai_runtime_control_provider_connections": dataSourceFastlyAIRuntimeControlProviderConnections(),
			"fastly_ai_runtime_control_providers":            dataSourceFastlyAIRuntimeControlProviders(),
			"fastly_ai_runtime_control_virtual_keys":         dataSourceFastlyAIRuntimeControlVirtualKeys(),
			"fastly_api_security_operations":                 dataSourceFastlyAPISecurityOperations(),
			"fastly_api_security_operation_tags":             dataSourceFastlyAPISecurityOperationTags(),
			"fastly_api_security_discovered_operations":      dataSourceFastlyAPISecurityDiscoveredOperations(),
			"fastly_audit_log_event_mapping":                 dataSourceFastlyAuditLogEventMapping(),
			"fastly_bot_management_bots":                     dataSourceFastlyBotManagementBots(),
			"fastly_bot_management_categories":               dataSourceFastlyBotManagementCategories(),
			"fastly_bot_management_workspace":                dataSourceFastlyBotManagementWorkspace(),
			"fastly_compute_acls":                            dataSourceFastlyComputeACLs(),
			"fastly_configstores":                            dataSourceFastlyConfigStores(),
			"fastly_datacenters":                             dataSourceFastlyDatacenters(),
			"fastly_dictionaries":                            dataSourceFastlyDictionaries(),
			"fastly_dns_zones":                               dataSourceFastlyDNSZones(),
			"fastly_domains":                                 dataSourceFastlyDomains(),
			"fastly_domains_v1":                              dataSourceFastlyDomainsV1(),
			"fastly_ip_ranges":                               dataSourceFastlyIPRanges(),
			"fastly_kvstores":                                dataSourceFastlyKVStores(),
			"fastly_ngwaf_alert_datadog_integration":         dataSourceFastlyNGWAFAlertDatadogIntegration(),
			"fastly_ngwaf_alert_jira_integration":            dataSourceFastlyNGWAFAlertJiraIntegration(),
			"fastly_ngwaf_alert_mailing_list_integration":    dataSourceFastlyNGWAFAlertMailingListIntegration(),
			"fastly_ngwaf_alert_microsoft_teams_integration": dataSourceFastlyNGWAFAlertMicrosoftTeamsIntegration(),
			"fastly_ngwaf_alert_opsgenie_integration":        dataSourceFastlyNGWAFAlertOpsgenieIntegration(),
			"fastly_ngwaf_alert_pagerduty_integration":       dataSourceFastlyNGWAFAlertPagerDutyIntegration(),
			"fastly_ngwaf_alert_slack_integration":           dataSourceFastlyNGWAFAlertSlackIntegration(),
			"fastly_ngwaf_alert_webhook_integration":         dataSourceFastlyNGWAFAlertWebhookIntegration(),
			"fastly_ngwaf_account_lists":                     dataSourceFastlyNGWAFAccountLists(),
			"fastly_ngwaf_account_rules":                     dataSourceFastlyNGWAFAccountRules(),
			"fastly_ngwaf_account_signals":                   dataSourceFastlyNGWAFAccountSignals(),
			"fastly_ngwaf_redactions":                        dataSourceFastlyNGWAFRedactions(),
			"fastly_ngwaf_thresholds":                        dataSourceFastlyNGWAFThresholds(),
			"fastly_ngwaf_workspace_lists":                   dataSourceFastlyNGWAFWorkspaceLists(),
			"fastly_ngwaf_workspace_rules":                   dataSourceFastlyNGWAFWorkspaceRules(),
			"fastly_ngwaf_workspace_signals":                 dataSourceFastlyNGWAFWorkspaceSignals(),
			"fastly_ngwaf_virtual_patches":                   dataSourceFastlyNGWAFVirtualPatches(),
			"fastly_ngwaf_workspaces":                        dataSourceFastlyNGWAFWorkspaces(),
			"fastly_package_hash":                            dataSourceFastlyPackageHash(),
			"fastly_secretstores":                            dataSourceFastlySecretStores(),
			"fastly_services":                                dataSourceFastlyServices(),
			"fastly_staging_ips":                             dataSourceFastlyStagingIPs(),
			"fastly_tls_activation":                          dataSourceFastlyTLSActivation(),
			"fastly_tsig_keys":                               dataSourceFastlyTSIGKeys(),
			"fastly_tls_activation_ids":                      dataSourceFastlyTLSActivationIDs(),
			"fastly_tls_certificate":                         dataSourceFastlyTLSCertificate(),
			"fastly_tls_certificate_ids":                     dataSourceFastlyTLSCertificateIDs(),
			"fastly_tls_configuration":                       dataSourceFastlyTLSConfiguration(),
			"fastly_tls_configuration_ids":                   dataSourceFastlyTLSConfigurationIDs(),
			"fastly_tls_domain":                              dataSourceFastlyTLSDomain(),
			"fastly_tls_platform_certificate":                dataSourceFastlyTLSPlatformCertificate(),
			"fastly_tls_platform_certificate_ids":            dataSourceFastlyTLSPlatformCertificateIDs(),
			"fastly_tls_private_key":                         dataSourceFastlyTLSPrivateKey(),
			"fastly_tls_private_key_ids":                     dataSourceFastlyTLSPrivateKeyIDs(),
			"fastly_tls_subscription":                        dataSourceFastlyTLSSubscription(),
			"fastly_tls_subscription_ids":                    dataSourceFastlyTLSSubscriptionIDs(),
			"fastly_vcl_snippets":                            dataSourceFastlyVCLSnippets(),
		},
		ResourcesMap: map[string]*schema.Resource{
			"fastly_ai_runtime_control_provider_connection":         resourceFastlyAIRuntimeControlProviderConnection(),
			"fastly_ai_runtime_control_virtual_key":                 resourceFastlyAIRuntimeControlVirtualKey(),
			"fastly_ai_runtime_control_virtual_key_failover_policy": resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicy(),
			"fastly_api_security_operation":                         resourceFastlyAPISecurityOperation(),
			"fastly_api_security_operation_tag":                     resourceFastlyAPISecurityOperationTag(),
			"fastly_alert":                                          resourceFastlyAlert(),
			"fastly_audit_log_event_mapping":                        resourceFastlyAuditLogEventMapping(),
			"fastly_bot_management_bot":                             resourceFastlyBotManagementBot(),
			"fastly_bot_management_category":                        resourceFastlyBotManagementCategory(),
			"fastly_bot_management_workspace":                       resourceFastlyBotManagementWorkspace(),
			"fastly_compute_acl_entries":                            resourceFastlyComputeACLEntries(),
			"fastly_compute_acl":                                    resourceFastlyComputeACL(),
			"fastly_configstore":                                    resourceFastlyConfigStore(),
			"fastly_configstore_entries":                            resourceFastlyConfigStoreEntries(),
			"fastly_custom_dashboard":                               resourceFastlyCustomDashboard(),
			"fastly_dns_zone":                                       resourceFastlyDNSZone(),
			"fastly_domain":                                         resourceFastlyDomain(),
			"fastly_domain_v1":                                      resourceFastlyDomainV1(),
			"fastly_domain_service_link":                            resourceFastlyDomainServiceLink(),
			"fastly_domain_v1_service_link":                         resourceFastlyDomainServiceLinkV1(),
			"fastly_integration":                                    resourceFastlyIntegration(),
			"fastly_kvstore":                                        resourceFastlyKVStore(),
			"fastly_ngwaf_account_list":                             resourceFastlyNGWAFAccountList(),
			"fastly_ngwaf_account_rule":                             resourceFastlyNGWAFAccountRule(),
			"fastly_ngwaf_account_signal":                           resourceFastlyNGWAFAccountSignal(),
			"fastly_ngwaf_alert_datadog_integration":                resourceFastlyNGWAFAlertDatadogIntegration(),
			"fastly_ngwaf_alert_jira_integration":                   resourceFastlyNGWAFAlertJiraIntegration(),
			"fastly_ngwaf_alert_mailing_list_integration":           resourceFastlyNGWAFAlertMailingListIntegration(),
			"fastly_ngwaf_alert_microsoft_teams_integration":        resourceFastlyNGWAFAlertMicrosoftTeamsIntegration(),
			"fastly_ngwaf_alert_opsgenie_integration":               resourceFastlyNGWAFAlertOpsgenieIntegration(),
			"fastly_ngwaf_alert_pagerduty_integration":              resourceFastlyNGWAFAlertPagerDutyIntegration(),
			"fastly_ngwaf_alert_slack_integration":                  resourceFastlyNGWAFAlertSlackIntegration(),
			"fastly_ngwaf_alert_webhook_integration":                resourceFastlyNGWAFAlertWebhookIntegration(),
			"fastly_ngwaf_redaction":                                resourceFastlyNGWAFRedaction(),
			"fastly_ngwaf_thresholds":                               resourceFastlyNGWAFThresholds(),
			"fastly_routing_config":                                 resourceFastlyRoutingConfig(),
			"fastly_routing_config_domain_link":                     resourceFastlyRoutingConfigDomainLink(),
			"fastly_ngwaf_virtual_patches":                          resourceFastlyNGWAFVirtualPatches(),
			"fastly_ngwaf_workspace":                                resourceFastlyNGWAFWorkspace(),
			"fastly_ngwaf_workspace_list":                           resourceFastlyNGWAFWorkspaceList(),
			"fastly_ngwaf_workspace_rule":                           resourceFastlyNGWAFWorkspaceRule(),
			"fastly_ngwaf_workspace_signal":                         resourceFastlyNGWAFWorkspaceSignal(),
			"fastly_object_storage_access_keys":                     resourceObjectStorageAccessKey(),
			"fastly_secretstore":                                    resourceFastlySecretStore(),
			"fastly_service_acl_entries":                            resourceServiceACLEntries(),
			"fastly_service_authorization":                          resourceServiceAuthorization(),
			"fastly_service_compute":                                resourceServiceCompute(),
			"fastly_service_dictionary_items":                       resourceServiceDictionaryItems(),
			"fastly_service_dynamic_snippet_content":                resourceServiceDynamicSnippetContent(),
			"fastly_service_vcl":                                    resourceServiceVCL(),
			"fastly_tls_activation":                                 resourceFastlyTLSActivation(),
			"fastly_tsig_key":                                       resourceFastlyTSIGKey(),
			"fastly_tls_certificate":                                resourceFastlyTLSCertificate(),
			"fastly_tls_mutual_authentication":                      resourceFastlyTLSMutualAuthentication(),
			"fastly_tls_platform_certificate":                       resourceFastlyTLSPlatformCertificate(),
			"fastly_tls_private_key":                                resourceFastlyTLSPrivateKey(),
			"fastly_tls_subscription":                               resourceFastlyTLSSubscription(),
			"fastly_tls_subscription_validation":                    resourceFastlyTLSSubscriptionValidation(),
			"fastly_user":                                           resourceUser(),
		},
	}

	provider.ConfigureContextFunc = func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
		config := Config{
			APIKey:     d.Get("api_key").(string),
			BaseURL:    d.Get("base_url").(string),
			ForceHTTP2: d.Get("force_http2").(bool),
			NoAuth:     d.Get("no_auth").(bool),
			UserAgent:  provider.UserAgent(TerraformProviderProductUserAgent, version.ProviderVersion),
			Context:    ctx,
		}
		return config.Client()
	}

	return provider
}
