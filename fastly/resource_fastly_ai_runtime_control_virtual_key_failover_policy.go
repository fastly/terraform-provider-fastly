package fastly

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
)

func resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicy() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyPut,
		ReadContext:   resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyRead,
		UpdateContext: resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyPut,
		DeleteContext: resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"key_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The ID of the virtual key this failover policy applies to.",
			},
			"rate_limit_429_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether `429` rate-limit responses trigger failover. Default `true`.",
			},
			"server_error_5xx_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether `5xx` server errors trigger failover. Default `true`.",
			},
			"target": {
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Description: "The ordered list of provider connections requests are sent to. The first entry is the primary connection; subsequent entries are fallbacks, tried in order.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"provider_connection_id": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "The ID of the provider connection.",
						},
					},
				},
			},
			"timeout_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether timeouts trigger failover. Default `true`.",
			},
		},
	}
}

// resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyPut handles both
// create and update, since the API replaces the whole policy on every PUT.
func resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyPut(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	keyID := d.Get("key_id").(string)

	i := key.UpdateFailoverPolicyInput{
		KeyID:                 new(keyID),
		Targets:               expandAIRuntimeControlFailoverTargets(d.Get("target").([]any)),
		TimeoutEnabled:        new(d.Get("timeout_enabled").(bool)),
		RateLimit429Enabled:   new(d.Get("rate_limit_429_enabled").(bool)),
		ServerError5xxEnabled: new(d.Get("server_error_5xx_enabled").(bool)),
	}

	log.Printf("[DEBUG] PUT: AI Runtime Control virtual key failover policy input: %#v", i)

	if _, err := key.UpdateFailoverPolicy(gofastly.NewContextForResourceID(ctx, keyID), conn, &i); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(keyID)

	return resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyRead(ctx, d, meta)
}

func resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := key.GetFailoverPolicyInput{
		KeyID: new(d.Id()),
	}

	log.Printf("[DEBUG] REFRESH: AI Runtime Control virtual key failover policy input: %#v", i)

	policy, err := key.GetFailoverPolicy(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i)
	if err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			log.Printf("[WARN] AI Runtime Control virtual key failover policy not found '%s'", d.Id())
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	if err := d.Set("key_id", d.Id()); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("target", flattenAIRuntimeControlFailoverTargets(policy.Targets)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("timeout_enabled", policy.TimeoutEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("rate_limit_429_enabled", policy.RateLimit429Enabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("server_error_5xx_enabled", policy.ServerError5xxEnabled); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

// There is no DELETE endpoint, so deletion restores the policy every key
// starts with. Omitting the targets clears them.
func resourceFastlyAIRuntimeControlVirtualKeyFailoverPolicyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := key.UpdateFailoverPolicyInput{
		KeyID:                 new(d.Id()),
		TimeoutEnabled:        new(true),
		RateLimit429Enabled:   new(true),
		ServerError5xxEnabled: new(true),
	}

	log.Printf("[DEBUG] DELETE: AI Runtime Control virtual key failover policy input: %#v", i)

	if _, err := key.UpdateFailoverPolicy(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i); err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}

func expandAIRuntimeControlFailoverTargets(v []any) []key.FailoverTarget {
	targets := make([]key.FailoverTarget, 0, len(v))
	for _, t := range v {
		m := t.(map[string]any)
		targets = append(targets, key.FailoverTarget{
			ProviderConnectionID: m["provider_connection_id"].(string),
		})
	}
	return targets
}

func flattenAIRuntimeControlFailoverTargets(targets []key.FailoverTarget) []map[string]any {
	result := make([]map[string]any, len(targets))
	for i, t := range targets {
		result[i] = map[string]any{
			"provider_connection_id": t.ProviderConnectionID,
		}
	}
	return result
}
