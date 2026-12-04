package fastly

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
)

// BackendServiceAttributeHandler provides a base implementation for ServiceAttributeDefinition.
type BackendServiceAttributeHandler struct {
	*DefaultServiceAttributeHandler
}

// NewServiceBackend returns a new resource.
func NewServiceBackend(sa ServiceMetadata) ServiceAttributeDefinition {
	return ToServiceAttributeDefinition(&BackendServiceAttributeHandler{
		&DefaultServiceAttributeHandler{
			key:             "backend",
			serviceMetadata: sa,
		},
	})
}

// Key returns the resource key.
func (h *BackendServiceAttributeHandler) Key() string {
	return h.key
}

// GetSchema returns the resource schema.
func (h *BackendServiceAttributeHandler) GetSchema() *schema.Schema {
	blockAttributes := map[string]*schema.Schema{
		"address": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "An IPv4, hostname, or IPv6 address for the Backend",
		},
		"between_bytes_timeout": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     10000,
			Description: "How long to wait between bytes in milliseconds. Default `10000`",
		},
		"connect_timeout": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     1000,
			Description: "How long to wait for a timeout in milliseconds. Default `1000`",
		},
		"error_threshold": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     0,
			Description: "Number of errors to allow before the Backend is marked as down. Default `0`",
		},
		"first_byte_timeout": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     15000,
			Description: "How long to wait for the first bytes in milliseconds. Default `15000`",
		},
		"healthcheck": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Name of a defined `healthcheck` to assign to this backend",
		},
		"keepalive_time": {
			Type:        schema.TypeInt,
			Optional:    true,
			Computed:    true,
			Description: "How long in seconds to keep a persistent connection to the backend between requests.",
		},
		"max_conn": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     200,
			Description: "Maximum number of connections for this Backend. Default `200`",
		},
		"max_lifetime": {
			Type:             schema.TypeInt,
			Optional:         true,
			Default:          0,
			Description:      "Maximum time from creation (in milliseconds) that a pooled HTTP keepalive connection will be eligible for reuse; 0 is treated as unlimited - which is the default behavior.",
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"max_tls_version": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Maximum allowed TLS version on SSL connections to this backend.",
		},
		"max_use": {
			Type:             schema.TypeInt,
			Optional:         true,
			Default:          0,
			Description:      "Maximum number of requests allowed over a single, pooled HTTP keepalive connection to this backend; 0 is treated as unlimited - which is the default behavior.",
			ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(0)),
		},
		"min_tls_version": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Minimum allowed TLS version on SSL connections to this backend.",
		},
		"name": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "Name for this Backend. Must be unique to this Service. It is important to note that changing this attribute will delete and recreate the resource",
		},
		"override_host": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "The hostname to override the Host header",
		},
		"port": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     80,
			Description: "The port number on which the Backend responds. Default `80`",
		},
		"share_key": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Value that when shared across backends will enable those backends to share the same health check.",
		},
		"shield": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "The POP of the shield designated to reduce inbound load. Valid values for `shield` are included in the `GET /datacenters` API response",
		},
		"ssl_ca_cert": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "CA certificate attached to origin.",
		},
		"ssl_cert_hostname": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Configure certificate validation. Does not affect SNI at all",
		},
		"ssl_check_cert": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "Be strict about checking SSL certs. Default `true`",
		},
		"ssl_ciphers": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Cipher list consisting of one or more cipher strings separated by colons. Commas or spaces are also acceptable separators but colons are normally used.",
		},
		"ssl_client_cert": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Client certificate attached to origin. Used when connecting to the backend",
			Sensitive:   !DisplaySensitiveFields,
		},
		"ssl_client_key": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Client key attached to origin. Used when connecting to the backend",
			Sensitive:   !DisplaySensitiveFields,
		},
		"ssl_sni_hostname": {
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Configure SNI in the TLS handshake. Does not affect cert validation at all",
		},
		"use_ssl": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: "Whether or not to use SSL to reach the Backend. Default `false`",
		},
		"weight": {
			Type:        schema.TypeInt,
			Optional:    true,
			Default:     100,
			Description: "The [portion of traffic](https://docs.fastly.com/en/guides/load-balancing-configuration#how-weight-affects-load-balancing) to send to this Backend. Each Backend receives weight / total of the traffic. Default `100`",
		},
	}

	// backend is optional in both VCL and Compute
	required := false

	if h.GetServiceMetadata().serviceType == ServiceTypeVCL {
		blockAttributes["auto_loadbalance"] = &schema.Schema{
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: "Denotes if this Backend should be included in the pool of backends that requests are load balanced against. Default `false`",
		}
		blockAttributes["request_condition"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "Name of a condition, which if met, will select this backend during a request.",
		}
		blockAttributes["prefer_ipv6"] = &schema.Schema{
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: "Prefer IPv6 connections to origins for hostname backends. Default `false`",
		}
		blockAttributes["iam_vendor"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "A label that identifies the storage vendor. Providing a value in this field enables IAM usage, and all other IAM fields depend on its value.",
		}
		blockAttributes["iam_product"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "If the backend is using IAM authentication, the IAM signature will use this as the product element.",
		}
		blockAttributes["iam_region"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "If the backend is using IAM authentication, this region will be used for signing and access.",
		}
		blockAttributes["iam_role"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "If the backend is using IAM authentication, the fully qualified role string supplied by the storage vendor.",
		}
		blockAttributes["iam_external_id"] = &schema.Schema{
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
			Description: "If the backend is using IAM authentication and the IAM system policy requires a matching external identifier, it should match this value. Your Fastly customer ID will be used if this attribute is not set.",
		}
		// TypeString so the API's null can be represented alongside true/false.
		blockAttributes["ssl_enable_pq_kex"] = &schema.Schema{
			Type:             schema.TypeString,
			Optional:         true,
			Default:          "default",
			Description:      "Whether to offer post-quantum key exchange for TLS 1.3 connections to this backend. One of `true`, `false`, or `default`; `default` follows the platform default (currently disabled). Default `default`",
			ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"true", "false", "default"}, false)),
		}
	} else {
		blockAttributes["prefer_ipv6"] = &schema.Schema{
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "Prefer IPv6 connections to origins for hostname backends. Default `true`",
		}
	}

	return &schema.Schema{
		Type:     schema.TypeSet,
		Required: required,
		Optional: !required,
		Elem: &schema.Resource{
			Schema: blockAttributes,
		},
	}
}

// Create creates the resource.
func (h *BackendServiceAttributeHandler) Create(ctx context.Context, d *schema.ResourceData, resource map[string]any, serviceVersion int, conn *gofastly.Client) error {
	opts := h.buildCreateBackendInput(d.Id(), serviceVersion, resource)

	log.Printf("[DEBUG] Create Backend Opts: %#v", opts)
	_, err := conn.CreateBackend(gofastly.NewContextForResourceID(ctx, d.Id()), &opts)
	if err != nil {
		return err
	}

	return nil
}

// Read refreshes the resource.
func (h *BackendServiceAttributeHandler) Read(ctx context.Context, d *schema.ResourceData, _ map[string]any, serviceVersion int, conn *gofastly.Client) error {
	localState := d.Get(h.GetKey()).(*schema.Set).List()

	if len(localState) > 0 || d.Get("imported").(bool) || d.Get("force_refresh").(bool) {
		log.Printf("[DEBUG] Refreshing Backends for (%s)", d.Id())
		remoteState, err := conn.ListBackends(gofastly.NewContextForResourceID(ctx, d.Id()), &gofastly.ListBackendsInput{
			ServiceID:      d.Id(),
			ServiceVersion: serviceVersion,
		})
		if err != nil {
			return fmt.Errorf("error looking up Backends for (%s), version (%v): %s", d.Id(), serviceVersion, err)
		}

		bl := flattenBackend(remoteState, h.GetServiceMetadata())
		if err := d.Set(h.GetKey(), bl); err != nil {
			log.Printf("[WARN] Error setting Backends for (%s): %s", d.Id(), err)
		}
	}

	return nil
}

// Update updates the resource.
func (h *BackendServiceAttributeHandler) Update(ctx context.Context, d *schema.ResourceData, resource, modified map[string]any, serviceVersion int, conn *gofastly.Client) error {
	opts := h.buildUpdateBackendInput(d.Id(), serviceVersion, resource, modified)

	log.Printf("[DEBUG] Update Backend Opts: %#v", opts)
	_, err := conn.UpdateBackend(gofastly.NewContextForResourceID(ctx, d.Id()), &opts)
	if err != nil {
		return err
	}
	return nil
}

// Delete deletes the resource.
func (h *BackendServiceAttributeHandler) Delete(ctx context.Context, d *schema.ResourceData, resource map[string]any, serviceVersion int, conn *gofastly.Client) error {
	opts := h.createDeleteBackendInput(d.Id(), serviceVersion, resource)

	log.Printf("[DEBUG] Fastly Backend removal opts: %#v", opts)
	err := conn.DeleteBackend(gofastly.NewContextForResourceID(ctx, d.Id()), &opts)
	if errRes, ok := err.(*gofastly.HTTPError); ok {
		if errRes.StatusCode != 404 {
			return err
		}
	} else if err != nil {
		return err
	}

	return nil
}

func (h *BackendServiceAttributeHandler) createDeleteBackendInput(service string, latestVersion int, bf map[string]any) gofastly.DeleteBackendInput {
	return gofastly.DeleteBackendInput{
		ServiceID:      service,
		ServiceVersion: latestVersion,
		Name:           bf["name"].(string),
	}
}

func (h *BackendServiceAttributeHandler) buildCreateBackendInput(service string, latestVersion int, resource map[string]any) gofastly.CreateBackendInput {
	opts := gofastly.CreateBackendInput{
		Address:             new(resource["address"].(string)),
		BetweenBytesTimeout: new(resource["between_bytes_timeout"].(int)),
		ConnectTimeout:      new(resource["connect_timeout"].(int)),
		ErrorThreshold:      new(resource["error_threshold"].(int)),
		FirstByteTimeout:    new(resource["first_byte_timeout"].(int)),
		HealthCheck:         new(resource["healthcheck"].(string)),
		MaxConn:             new(resource["max_conn"].(int)),
		Name:                new(resource["name"].(string)),
		Port:                new(resource["port"].(int)),
		PreferIPv6:          new(gofastly.Compatibool(resource["prefer_ipv6"].(bool))),
		SSLCheckCert:        new(gofastly.Compatibool(resource["ssl_check_cert"].(bool))),
		ServiceID:           service,
		ServiceVersion:      latestVersion,
		Shield:              new(resource["shield"].(string)),
		UseSSL:              new(gofastly.Compatibool(resource["use_ssl"].(bool))),
		Weight:              new(resource["weight"].(int)),
	}

	if resource["keepalive_time"].(int) > 0 {
		opts.KeepAliveTime = new(resource["keepalive_time"].(int))
	}

	if resource["max_lifetime"].(int) > 0 {
		opts.MaxLifetime = new(resource["max_lifetime"].(int))
	}
	if resource["max_use"].(int) > 0 {
		opts.MaxUse = new(resource["max_use"].(int))
	}

	// WARNING: The following fields shouldn't have an empty string passed.
	// As it will cause the Fastly API to return an error.
	// This is because go-fastly v7+ will not 'omitempty' due to pointer type.
	if resource["min_tls_version"].(string) != "" {
		opts.MinTLSVersion = new(resource["min_tls_version"].(string))
	}
	if resource["max_tls_version"].(string) != "" {
		opts.MaxTLSVersion = new(resource["max_tls_version"].(string))
	}
	if resource["override_host"].(string) != "" {
		opts.OverrideHost = new(resource["override_host"].(string))
	}
	if resource["share_key"].(string) != "" {
		opts.ShareKey = new(resource["share_key"].(string))
	}
	if resource["ssl_ca_cert"].(string) != "" {
		opts.SSLCACert = new(resource["ssl_ca_cert"].(string))
	}
	if resource["ssl_cert_hostname"].(string) != "" {
		opts.SSLCertHostname = new(resource["ssl_cert_hostname"].(string))
	}
	if resource["ssl_ciphers"].(string) != "" {
		opts.SSLCiphers = new(resource["ssl_ciphers"].(string))
	}
	if resource["ssl_client_cert"].(string) != "" {
		opts.SSLClientCert = new(resource["ssl_client_cert"].(string))
	}
	if resource["ssl_client_key"].(string) != "" {
		opts.SSLClientKey = new(resource["ssl_client_key"].(string))
	}
	if resource["ssl_sni_hostname"].(string) != "" {
		opts.SSLSNIHostname = new(resource["ssl_sni_hostname"].(string))
	}

	if h.GetServiceMetadata().serviceType == ServiceTypeVCL {
		opts.AutoLoadbalance = new(gofastly.Compatibool(resource["auto_loadbalance"].(bool)))
		opts.RequestCondition = new(resource["request_condition"].(string))
		opts.IAMVendor = new(resource["iam_vendor"].(string))
		opts.IAMRegion = new(resource["iam_region"].(string))
		opts.IAMProduct = new(resource["iam_product"].(string))
		opts.IAMRole = new(resource["iam_role"].(string))
		opts.IAMExternalID = new(resource["iam_external_id"].(string))
		opts.SSLEnablePQKEX = expandNullableBool(resource["ssl_enable_pq_kex"].(string))
	}
	return opts
}

func (h *BackendServiceAttributeHandler) buildUpdateBackendInput(serviceID string, latestVersion int, resource, modified map[string]any) gofastly.UpdateBackendInput {
	opts := gofastly.UpdateBackendInput{
		ServiceID:      serviceID,
		ServiceVersion: latestVersion,
		Name:           resource["name"].(string),
	}

	// NOTE: When converting from an interface{} we lose the underlying type.
	// Converting to the wrong type will result in a runtime panic.
	if v, ok := modified["address"]; ok {
		opts.Address = new(v.(string))
	}
	if v, ok := modified["port"]; ok {
		opts.Port = new(v.(int))
	}
	if v, ok := modified["override_host"]; ok {
		opts.OverrideHost = new(v.(string))
	}
	if v, ok := modified["connect_timeout"]; ok {
		opts.ConnectTimeout = new(v.(int))
	}
	if v, ok := modified["keepalive_time"]; ok {
		opts.KeepAliveTime = new(v.(int))
	}
	if v, ok := modified["max_lifetime"]; ok {
		opts.MaxLifetime = new(v.(int))
	}
	if v, ok := modified["max_use"]; ok {
		opts.MaxUse = new(v.(int))
	}
	if v, ok := modified["max_conn"]; ok {
		opts.MaxConn = new(v.(int))
	}
	if v, ok := modified["error_threshold"]; ok {
		opts.ErrorThreshold = new(v.(int))
	}
	if v, ok := modified["first_byte_timeout"]; ok {
		opts.FirstByteTimeout = new(v.(int))
	}
	if v, ok := modified["between_bytes_timeout"]; ok {
		opts.BetweenBytesTimeout = new(v.(int))
	}
	if v, ok := modified["weight"]; ok {
		opts.Weight = new(v.(int))
	}
	if v, ok := modified["request_condition"]; ok {
		if h.GetServiceMetadata().serviceType == ServiceTypeVCL {
			opts.RequestCondition = new(v.(string))
		}
	}
	if v, ok := modified["healthcheck"]; ok {
		opts.HealthCheck = new(v.(string))
	}
	// NOTE: An empty string value will be coerced by Northstar into a null.
	// This will allow the share_key to be unset.
	if v, ok := modified["share_key"]; ok {
		opts.ShareKey = new(v.(string))
	}
	if v, ok := modified["shield"]; ok {
		opts.Shield = new(v.(string))
	}
	if v, ok := modified["ssl_ca_cert"]; ok {
		opts.SSLCACert = new(v.(string))
	}
	if v, ok := modified["ssl_client_cert"]; ok {
		opts.SSLClientCert = new(v.(string))
	}
	if v, ok := modified["ssl_client_key"]; ok {
		opts.SSLClientKey = new(v.(string))
	}
	if v, ok := modified["ssl_cert_hostname"]; ok {
		opts.SSLCertHostname = new(v.(string))
	}
	if v, ok := modified["ssl_sni_hostname"]; ok {
		opts.SSLSNIHostname = new(v.(string))
	}
	if v, ok := modified["min_tls_version"]; ok {
		opts.MinTLSVersion = new(v.(string))
	}
	if v, ok := modified["max_tls_version"]; ok {
		opts.MaxTLSVersion = new(v.(string))
	}
	if v, ok := modified["ssl_ciphers"]; ok {
		opts.SSLCiphers = new(v.(string))
	}
	// Always set optional boolean values to preserve state
	opts.UseSSL = new(gofastly.Compatibool(resource["use_ssl"].(bool)))
	opts.SSLCheckCert = new(gofastly.Compatibool(resource["ssl_check_cert"].(bool)))
	opts.PreferIPv6 = new(gofastly.Compatibool(resource["prefer_ipv6"].(bool)))

	if h.GetServiceMetadata().serviceType == ServiceTypeVCL {
		opts.AutoLoadbalance = new(gofastly.Compatibool(resource["auto_loadbalance"].(bool)))
		if v, ok := modified["iam_vendor"]; ok {
			opts.IAMVendor = new(v.(string))
		}
		if v, ok := modified["iam_region"]; ok {
			opts.IAMRegion = new(v.(string))
		}
		if v, ok := modified["iam_product"]; ok {
			opts.IAMProduct = new(v.(string))
		}
		if v, ok := modified["iam_role"]; ok {
			opts.IAMRole = new(v.(string))
		}
		if v, ok := modified["iam_external_id"]; ok {
			opts.IAMExternalID = new(v.(string))
		}
		if v, ok := modified["ssl_enable_pq_kex"]; ok {
			opts.SSLEnablePQKEX = gofastly.ToNullable(expandNullableBool(v.(string)))
		}
	}

	return opts
}

// flattenBackend models data into format suitable for saving to Terraform state.
func flattenBackend(remoteState []*gofastly.Backend, sa ServiceMetadata) []map[string]any {
	result := make([]map[string]any, 0, len(remoteState))

	for _, resource := range remoteState {
		data := map[string]any{}

		if resource.Address != nil {
			data["address"] = *resource.Address
		}
		if resource.BetweenBytesTimeout != nil {
			data["between_bytes_timeout"] = *resource.BetweenBytesTimeout
		}
		if resource.ConnectTimeout != nil {
			data["connect_timeout"] = *resource.ConnectTimeout
		}
		if resource.ErrorThreshold != nil {
			data["error_threshold"] = *resource.ErrorThreshold
		}
		if resource.FirstByteTimeout != nil {
			data["first_byte_timeout"] = *resource.FirstByteTimeout
		}
		if resource.HealthCheck != nil {
			data["healthcheck"] = *resource.HealthCheck
		}
		if resource.KeepAliveTime != nil {
			data["keepalive_time"] = *resource.KeepAliveTime
		}
		if resource.MaxConn != nil {
			data["max_conn"] = *resource.MaxConn
		}
		if resource.MaxLifetime != nil {
			data["max_lifetime"] = *resource.MaxLifetime
		}
		if resource.MaxUse != nil {
			data["max_use"] = *resource.MaxUse
		}
		if resource.MaxTLSVersion != nil {
			data["max_tls_version"] = *resource.MaxTLSVersion
		}
		if resource.MinTLSVersion != nil {
			data["min_tls_version"] = *resource.MinTLSVersion
		}
		if resource.Name != nil {
			data["name"] = *resource.Name
		}
		if resource.OverrideHost != nil {
			data["override_host"] = *resource.OverrideHost
		}
		if resource.Port != nil {
			data["port"] = *resource.Port
		}
		if resource.PreferIPv6 != nil {
			data["prefer_ipv6"] = *resource.PreferIPv6
		}
		if resource.ShareKey != nil {
			data["share_key"] = *resource.ShareKey
		}
		if resource.SSLCACert != nil {
			data["ssl_ca_cert"] = *resource.SSLCACert
		}
		if resource.SSLCertHostname != nil {
			data["ssl_cert_hostname"] = *resource.SSLCertHostname
		}
		if resource.SSLCheckCert != nil {
			data["ssl_check_cert"] = *resource.SSLCheckCert
		}
		if resource.SSLCiphers != nil {
			data["ssl_ciphers"] = *resource.SSLCiphers
		}
		if resource.SSLClientCert != nil {
			data["ssl_client_cert"] = *resource.SSLClientCert
		}
		if resource.SSLClientKey != nil {
			data["ssl_client_key"] = *resource.SSLClientKey
		}
		if resource.SSLSNIHostname != nil {
			data["ssl_sni_hostname"] = *resource.SSLSNIHostname
		}
		if resource.Shield != nil {
			data["shield"] = *resource.Shield
		}
		if resource.UseSSL != nil {
			data["use_ssl"] = *resource.UseSSL
		}
		if resource.Weight != nil {
			data["weight"] = *resource.Weight
		}

		if sa.serviceType == ServiceTypeVCL {
			if resource.AutoLoadbalance != nil {
				data["auto_loadbalance"] = *resource.AutoLoadbalance
			}
			if resource.RequestCondition != nil {
				data["request_condition"] = *resource.RequestCondition
			}
			if resource.IAMVendor != nil {
				data["iam_vendor"] = *resource.IAMVendor
			}
			if resource.IAMRegion != nil {
				data["iam_region"] = *resource.IAMRegion
			}
			if resource.IAMProduct != nil {
				data["iam_product"] = *resource.IAMProduct
			}
			if resource.IAMRole != nil {
				data["iam_role"] = *resource.IAMRole
			}
			if resource.IAMExternalID != nil {
				data["iam_external_id"] = *resource.IAMExternalID
			}
			data["ssl_enable_pq_kex"] = flattenNullableBool(resource.SSLEnablePQKEX)
		}

		result = append(result, data)
	}
	return result
}

// expandNullableBool converts a "true"/"false"/"default" string to a *bool,
// where "default" is nil (null).
func expandNullableBool(v string) *bool {
	switch v {
	case "true":
		return new(true)
	case "false":
		return new(false)
	}
	// "default" is null; the schema rejects any other value.
	return nil
}

// flattenNullableBool is the inverse of expandNullableBool.
func flattenNullableBool(v *bool) string {
	if v == nil {
		return "default"
	}
	return strconv.FormatBool(*v)
}
