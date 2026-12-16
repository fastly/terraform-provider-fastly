package fastly

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
)

func resourceFastlyAIRuntimeControlVirtualKey() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceFastlyAIRuntimeControlVirtualKeyCreate,
		ReadContext:   resourceFastlyAIRuntimeControlVirtualKeyRead,
		UpdateContext: resourceFastlyAIRuntimeControlVirtualKeyUpdate,
		DeleteContext: resourceFastlyAIRuntimeControlVirtualKeyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: forceNewOnExpiresAtRemoval,
		Schema: map[string]*schema.Schema{
			// Only the create (and rotate, which this provider does not
			// expose) response includes the token, so it can only be
			// captured here; subsequent refreshes must leave it untouched.
			"access_token": {
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   !DisplaySensitiveFields,
				Description: "The access token for this virtual key. Only returned by the API when the key is created, and cannot be retrieved again afterward.",
			},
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
			"expires_at": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "The date and time the virtual key expires, in RFC 3339 format. Clearing this forces a new virtual key to be created.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.IsRFC3339Time),
				DiffSuppressFunc: diffSuppressEquivalentRFC3339,
			},
			"last_used_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Timestamp (UTC) of when the virtual key was last used to make a request.",
			},
			"model": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "The AI model identifier, e.g. `claude-sonnet-4-20250514`.",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The display name of the virtual key.",
			},
			// The Terraform SDK reserves the field name "provider" on every
			// resource, so the API's `provider` field is exposed as
			// `provider_name`.
			"provider_name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The AI model provider name, e.g. `Anthropic`.",
			},
			"rpm_limit": {
				Type:             schema.TypeInt,
				Optional:         true,
				Description:      "The requests-per-minute rate limit for this virtual key. Omit for no limit.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(1)),
			},
			"security_action": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				Description:      "The action AI Firewall takes when it detects a violation on a request made with this virtual key. One of `log`, `block`, or `replace`.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{"log", "block", "replace"}, false)),
			},
			"security_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Computed:    true,
				Description: "Whether AI Firewall is enabled for requests made with this virtual key.",
			},
			"spend_limit_enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Whether spend tracking is enabled for this virtual key. Default `false`.",
			},
			"spend_limit_enabled_on": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Timestamp (UTC) of when `spend_limit_enabled` was last set to `true`. Not cleared when the spend limit is later disabled.",
			},
			"tpm_limit": {
				Type:             schema.TypeInt,
				Optional:         true,
				Description:      "The tokens-per-minute rate limit for this virtual key. Omit for no limit.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.IntAtLeast(1)),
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
		},
	}
}

func resourceFastlyAIRuntimeControlVirtualKeyCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := key.CreateInput{
		Name:     new(d.Get("name").(string)),
		Provider: new(d.Get("provider_name").(string)),
	}

	if v, ok := d.GetOk("model"); ok {
		i.Model = new(v.(string))
	}
	// GetOkExists is needed so an explicit `false` is still sent.
	//nolint:staticcheck
	if v, ok := d.GetOkExists("security_enabled"); ok {
		i.SecurityEnabled = new(v.(bool))
	}
	if v, ok := d.GetOk("security_action"); ok {
		i.SecurityAction = new(v.(string))
	}
	if v, ok := d.GetOk("rpm_limit"); ok {
		i.RPMLimit = new(v.(int))
	}
	if v, ok := d.GetOk("tpm_limit"); ok {
		i.TPMLimit = new(v.(int))
	}

	if v, ok := d.GetOk("expires_at"); ok {
		expiresAt, err := time.Parse(time.RFC3339, v.(string))
		if err != nil {
			return diag.FromErr(err)
		}
		i.ExpiresAt = &expiresAt
	}

	log.Printf("[DEBUG] CREATE: AI Runtime Control virtual key input: %#v", i)

	vk, err := key.Create(ctx, conn, &i)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(vk.ID)

	if vk.AccessToken == "" {
		return diag.Errorf("error: AI Runtime Control virtual key access token is empty")
	}
	if err := d.Set("access_token", vk.AccessToken); err != nil {
		return diag.FromErr(err)
	}

	var diags diag.Diagnostics

	// The API does not accept spend_limit_enabled on create, only on update.
	// A failure here is a warning rather than an error, so the key and its
	// access token are kept and the next apply retries the update in place.
	if d.Get("spend_limit_enabled").(bool) {
		u := key.UpdateInput{
			KeyID:             new(vk.ID),
			SpendLimitEnabled: new(true),
		}
		if _, err := key.Update(gofastly.NewContextForResourceID(ctx, vk.ID), conn, &u); err != nil {
			diags = append(diags, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  "Virtual key created, but spend_limit_enabled could not be enabled",
				Detail:   fmt.Sprintf("%s. Run terraform apply again to retry.", err),
			})
		}
	}

	return append(diags, resourceFastlyAIRuntimeControlVirtualKeyRead(ctx, d, meta)...)
}

func resourceFastlyAIRuntimeControlVirtualKeyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := key.GetInput{
		KeyID: new(d.Id()),
	}

	log.Printf("[DEBUG] REFRESH: AI Runtime Control virtual key input: %#v", i)

	vk, err := key.Get(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i)
	if err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			log.Printf("[WARN] AI Runtime Control virtual key not found '%s'", d.Id())
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	// Virtual keys are soft deleted, so a deleted key may still be returned
	// rather than 404ing.
	if vk.DeletedAt != nil {
		log.Printf("[WARN] AI Runtime Control virtual key deleted '%s'", d.Id())
		d.SetId("")
		return nil
	}

	if err := d.Set("name", vk.Name); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("model", vk.Model); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("provider_name", vk.Provider); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("type", vk.Type); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("created_at", vk.CreatedAt); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("created_by", vk.CreatedBy); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("updated_at", vk.UpdatedAt); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("user_id", vk.UserID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("expires_at", vk.ExpiresAt); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("last_used_at", vk.LastUsedAt); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("security_enabled", gofastly.ToValue(vk.SecurityEnabled)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("security_action", gofastly.ToValue(vk.SecurityAction)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("rpm_limit", gofastly.ToValue(vk.RPMLimit)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("tpm_limit", gofastly.ToValue(vk.TPMLimit)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("spend_limit_enabled", vk.SpendLimitEnabled); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("spend_limit_enabled_on", vk.SpendLimitEnabledOn); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFastlyAIRuntimeControlVirtualKeyUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	// The API applies a partial update, so only send what actually changed.
	i := key.UpdateInput{
		KeyID: new(d.Id()),
	}

	if d.HasChange("name") {
		i.Name = new(d.Get("name").(string))
	}
	if d.HasChange("model") {
		if v, ok := d.GetOk("model"); ok {
			i.Model = new(v.(string))
		}
	}
	if d.HasChange("provider_name") {
		i.Provider = new(d.Get("provider_name").(string))
	}
	if d.HasChange("expires_at") {
		if v, ok := d.GetOk("expires_at"); ok {
			expiresAt, err := time.Parse(time.RFC3339, v.(string))
			if err != nil {
				return diag.FromErr(err)
			}
			i.ExpiresAt = &expiresAt
		}
	}
	if d.HasChange("security_enabled") {
		i.SecurityEnabled = new(d.Get("security_enabled").(bool))
	}
	if d.HasChange("security_action") {
		if v, ok := d.GetOk("security_action"); ok {
			i.SecurityAction = new(v.(string))
		}
	}
	if d.HasChange("rpm_limit") {
		i.RPMLimit = nullableLimit(d.Get("rpm_limit").(int))
	}
	if d.HasChange("tpm_limit") {
		i.TPMLimit = nullableLimit(d.Get("tpm_limit").(int))
	}
	if d.HasChange("spend_limit_enabled") {
		i.SpendLimitEnabled = new(d.Get("spend_limit_enabled").(bool))
	}

	log.Printf("[DEBUG] UPDATE: AI Runtime Control virtual key input: %#v", i)

	if _, err := key.Update(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i); err != nil {
		return diag.FromErr(err)
	}

	return resourceFastlyAIRuntimeControlVirtualKeyRead(ctx, d, meta)
}

func resourceFastlyAIRuntimeControlVirtualKeyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := key.DeleteInput{
		KeyID: new(d.Id()),
	}

	log.Printf("[DEBUG] DELETE: AI Runtime Control virtual key input: %#v", i)

	if err := key.Delete(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i); err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}

// forceNewOnExpiresAtRemoval replaces the key when expires_at is removed,
// since an expiration cannot be cleared in place.
func forceNewOnExpiresAtRemoval(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if !d.HasChange("expires_at") {
		return nil
	}
	o, n := d.GetChange("expires_at")
	if o.(string) != "" && n.(string) == "" {
		return d.ForceNew("expires_at")
	}
	return nil
}

// nullableLimit maps an unset (zero) rate limit to an explicit null, which
// the API treats as "no limit".
func nullableLimit(v int) *gofastly.Nullable[int] {
	if v == 0 {
		return gofastly.NullValue[int]()
	}
	return gofastly.NewNullable(v)
}

// diffSuppressEquivalentRFC3339 treats two RFC 3339 timestamps as equal when
// they denote the same instant, so that a UTC value returned by the API does
// not conflict with an equivalent offset-based value in the configuration.
func diffSuppressEquivalentRFC3339(_, oldValue, newValue string, _ *schema.ResourceData) bool {
	if oldValue == "" || newValue == "" {
		return false
	}

	oldTime, err := time.Parse(time.RFC3339, oldValue)
	if err != nil {
		return false
	}
	newTime, err := time.Parse(time.RFC3339, newValue)
	if err != nil {
		return false
	}

	return oldTime.Equal(newTime)
}
