package fastly

import (
	"context"
	"encoding/json"
	"log"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/fastly/terraform-provider-fastly/fastly/hashcode"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/providerconnection"
)

func dataSourceFastlyAIRuntimeControlProviderConnections() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceFastlyAIRuntimeControlProviderConnectionsRead,
		Schema: map[string]*schema.Schema{
			"provider_connections": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The provider connections configured for your customer account.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"auth_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "How AI Runtime Control authenticates with the provider. One of `api-key`, `aws-iam`, or `gcp-iam`.",
						},
						"base_url": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The base URL of the provider's API. Only set for `api-key` connections.",
						},
						"created_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the provider connection was created.",
						},
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The ID of the provider connection.",
						},
						"models": {
							Type:        schema.TypeList,
							Computed:    true,
							Description: "The AI model identifiers this provider connection is allowed to use.",
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The display name of the provider connection.",
						},
						"region": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The cloud region API requests are sent to. Only set for `aws-iam` and `gcp-iam` connections.",
						},
						"secret_id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "An opaque identifier for the secret material backing this provider connection. Not the secret itself.",
						},
						"updated_at": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Timestamp (UTC) of when the provider connection was last updated.",
						},
					},
				},
			},
			"total": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The total number of provider connections returned.",
			},
		},
	}
}

func dataSourceFastlyAIRuntimeControlProviderConnectionsRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	log.Printf("[DEBUG] Reading AI Runtime Control provider connections")

	remoteState, err := providerconnection.List(ctx, conn, &providerconnection.ListInput{})
	if err != nil {
		return diag.Errorf("error fetching AI Runtime Control provider connections: %s", err)
	}

	all := remoteState.Data

	hashBase, _ := json.Marshal(all)
	d.SetId(strconv.Itoa(hashcode.String(string(hashBase))))

	if err := d.Set("provider_connections", flattenAIRuntimeControlProviderConnections(all)); err != nil {
		return diag.Errorf("error setting provider_connections: %s", err)
	}
	if err := d.Set("total", len(all)); err != nil {
		return diag.Errorf("error setting total: %s", err)
	}

	return nil
}

func flattenAIRuntimeControlProviderConnections(remoteState []providerconnection.ProviderConnection) []map[string]any {
	result := make([]map[string]any, len(remoteState))

	for i, pc := range remoteState {
		result[i] = map[string]any{
			"id":         pc.ID,
			"name":       pc.Name,
			"auth_type":  aiRuntimeControlAuthType(pc.AuthType),
			"models":     pc.Models,
			"base_url":   pc.BaseURL,
			"region":     pc.Region,
			"secret_id":  pc.SecretID,
			"created_at": pc.CreatedAt,
			"updated_at": pc.UpdatedAt,
		}
	}

	return result
}
