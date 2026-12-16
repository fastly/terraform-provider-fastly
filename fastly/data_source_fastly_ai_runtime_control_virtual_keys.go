package fastly

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/fastly/terraform-provider-fastly/fastly/hashcode"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
)

func dataSourceFastlyAIRuntimeControlVirtualKeys() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceFastlyAIRuntimeControlVirtualKeysRead,
		Schema: map[string]*schema.Schema{
			"include_deleted": {
				Type:        schema.TypeBool,
				Optional:    true,
				Description: "Include deleted virtual keys in the results. Default `false`.",
			},
			"model": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter the results by AI model identifier.",
			},
			// The Terraform SDK reserves the field name "provider" on every
			// data source, so the API's `provider` filter is exposed as
			// `provider_name`.
			"provider_name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter the results by AI model provider name.",
			},
			"search": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filter the results to virtual keys whose name contains this substring.",
			},
			"total": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The total number of virtual keys returned.",
			},
			"virtual_keys": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The virtual keys matching the given filters. Access tokens are never returned by this endpoint.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"created_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the virtual key was created.",
						},
						"created_by": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The display name of the user who created the virtual key.",
						},
						"customer_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The ID of the customer account that owns the virtual key.",
						},
						"deleted_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the virtual key was deleted. Only set when `include_deleted` is `true`.",
						},
						"expires_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The date and time the virtual key expires, in RFC 3339 format. Empty if the virtual key doesn't expire.",
						},
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The ID of the virtual key.",
						},
						"last_used_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the virtual key was last used to make a request. Empty if the virtual key has never been used.",
						},
						"model": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The AI model identifier.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The display name of the virtual key.",
						},
						"provider": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The AI model provider name.",
						},
						"rpm_limit": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The requests-per-minute rate limit for the virtual key. `0` if there is no limit.",
						},
						"security_action": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The action AI Firewall takes when it detects a violation. One of `log`, `block`, or `replace`. Empty if it has not been set.",
						},
						"security_enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether AI Firewall is enabled for requests made with the virtual key.",
						},
						"spend_limit_enabled": {
							Type:        schema.TypeBool,
							Computed:    true,
							Description: "Whether spend tracking is enabled for the virtual key.",
						},
						"spend_limit_enabled_on": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when `spend_limit_enabled` was last set to `true`. Empty if it has never been enabled.",
						},
						"tpm_limit": {
							Type:        schema.TypeInt,
							Computed:    true,
							Description: "The tokens-per-minute rate limit for the virtual key. `0` if there is no limit.",
						},
						"type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The type of the resource.",
						},
						"updated_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the virtual key was last updated.",
						},
						"user_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The ID of the user who created the virtual key.",
						},
						"user_name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The display name of the user who created the virtual key.",
						},
					},
				},
			},
		},
	}
}

func dataSourceFastlyAIRuntimeControlVirtualKeysRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	log.Printf("[DEBUG] Reading AI Runtime Control virtual keys")

	// Request the largest page the API allows to minimise round trips.
	limit := 100

	i := key.ListInput{
		Limit:          &limit,
		IncludeDeleted: new(d.Get("include_deleted").(bool)),
	}
	if v, ok := d.GetOk("model"); ok {
		i.Model = new(v.(string))
	}
	if v, ok := d.GetOk("provider_name"); ok {
		i.Provider = new(v.(string))
	}
	if v, ok := d.GetOk("search"); ok {
		i.Search = new(v.(string))
	}

	all, err := key.List(ctx, conn, &i)
	if err != nil {
		return diag.Errorf("error fetching AI Runtime Control virtual keys: %s", err)
	}

	hashBase, _ := json.Marshal(all)
	d.SetId(strconv.Itoa(hashcode.String(string(hashBase))))

	if err := d.Set("virtual_keys", flattenAIRuntimeControlVirtualKeys(all)); err != nil {
		return diag.Errorf("error setting virtual_keys: %s", err)
	}
	if err := d.Set("total", len(all)); err != nil {
		return diag.Errorf("error setting total: %s", err)
	}

	return nil
}

func flattenAIRuntimeControlVirtualKeys(remoteState []key.VirtualKeyListItem) []map[string]any {
	result := make([]map[string]any, len(remoteState))

	for i, vk := range remoteState {
		result[i] = map[string]any{
			"id":           vk.ID,
			"type":         vk.Type,
			"name":         vk.Name,
			"model":        vk.Model,
			"provider":     vk.Provider,
			"user_id":      vk.UserID,
			"user_name":    vk.UserName,
			"customer_id":  vk.CustomerID,
			"created_at":   vk.CreatedAt,
			"created_by":   vk.CreatedBy,
			"updated_at":   vk.UpdatedAt,
			"expires_at":   gofastly.ToValue(vk.ExpiresAt),
			"deleted_at":   gofastly.ToValue(vk.DeletedAt),
			"last_used_at": gofastly.ToValue(vk.LastUsedAt),

			"security_enabled":       gofastly.ToValue(vk.SecurityEnabled),
			"security_action":        gofastly.ToValue(vk.SecurityAction),
			"rpm_limit":              gofastly.ToValue(vk.RPMLimit),
			"tpm_limit":              gofastly.ToValue(vk.TPMLimit),
			"spend_limit_enabled":    vk.SpendLimitEnabled,
			"spend_limit_enabled_on": gofastly.ToValue(vk.SpendLimitEnabledOn),
		}
	}

	return result
}
