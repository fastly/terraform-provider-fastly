package fastly

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/providerconnection"
)

const (
	aiRuntimeControlAuthTypeAPIKey = "api-key"
	aiRuntimeControlAuthTypeAWSIAM = "aws-iam"
	aiRuntimeControlAuthTypeGCPIAM = "gcp-iam"
)

var aiRuntimeControlGCPIdentifierPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{3,31}$`)

func resourceFastlyAIRuntimeControlProviderConnection() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceFastlyAIRuntimeControlProviderConnectionCreate,
		ReadContext:   resourceFastlyAIRuntimeControlProviderConnectionRead,
		UpdateContext: resourceFastlyAIRuntimeControlProviderConnectionUpdate,
		DeleteContext: resourceFastlyAIRuntimeControlProviderConnectionDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: validateAIRuntimeControlProviderConnectionAuthDiff,
		Schema: map[string]*schema.Schema{
			"api_key": {
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   !DisplaySensitiveFields,
				Description: "The provider's secret API key. Required when `auth_type` is `api-key`, and not allowed otherwise. Never returned by the API, so it cannot be reconciled with the remote state.",
			},
			"auth_type": {
				Type:             schema.TypeString,
				Optional:         true,
				Default:          aiRuntimeControlAuthTypeAPIKey,
				ForceNew:         true,
				Description:      "How AI Runtime Control authenticates with the provider. One of `api-key`, `aws-iam`, or `gcp-iam`. Default `api-key`. `api-key` authenticates with the provider's API key, `aws-iam` assumes an IAM role in your AWS account to call Amazon Bedrock, and `gcp-iam` uses workload identity federation to call Google Vertex AI. Changing this forces a new provider connection to be created.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringInSlice([]string{aiRuntimeControlAuthTypeAPIKey, aiRuntimeControlAuthTypeAWSIAM, aiRuntimeControlAuthTypeGCPIAM}, false)),
				// Connections created before auth_type existed have no value in
				// state until the next refresh, and must not be replaced.
				DiffSuppressFunc: func(_, oldValue, newValue string, d *schema.ResourceData) bool {
					return d.Id() != "" && oldValue == "" && newValue == aiRuntimeControlAuthTypeAPIKey
				},
			},
			"base_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The base URL of the provider's API, e.g. `https://api.openai.com`. Required when `auth_type` is `api-key`, and not allowed otherwise. Must be an absolute http or https URL, and must not include a `/v1` suffix, which the API appends automatically. Trailing slashes are stripped.",
			},
			"created_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Timestamp (UTC) of when the provider connection was created.",
			},
			"customer_role_arn": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The ARN of the IAM role in your AWS account that AI Runtime Control assumes to call Amazon Bedrock. Required when `auth_type` is `aws-iam`, and not allowed otherwise. Never returned by the API, so it cannot be reconciled with the remote state.",
			},
			"models": {
				Type:        schema.TypeSet,
				Required:    true,
				MinItems:    1,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "The set of AI model identifiers this provider connection is allowed to use, e.g. `[\"gpt-4o\", \"gpt-4o-mini\"]`.",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The display name of the provider connection. Must be `bedrock` when `auth_type` is `aws-iam`, and `vertex` when `auth_type` is `gcp-iam`. Changing this forces a new provider connection to be created.",
			},
			"pool_id": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "The Google Cloud workload identity pool ID. Required when `auth_type` is `gcp-iam`, and not allowed otherwise. Must be 4 to 32 lowercase letters, digits, or hyphens, starting with a letter. Never returned by the API, so it cannot be reconciled with the remote state.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringMatch(aiRuntimeControlGCPIdentifierPattern, "must be 4 to 32 lowercase letters, digits, or hyphens, starting with a letter")),
			},
			"project_id": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The Google Cloud project ID. Required when `auth_type` is `gcp-iam`, and not allowed otherwise. Never returned by the API, so it cannot be reconciled with the remote state.",
			},
			"project_number": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The Google Cloud project number. Required when `auth_type` is `gcp-iam`, and not allowed otherwise. Never returned by the API, so it cannot be reconciled with the remote state.",
			},
			"region": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The cloud region API requests are sent to, e.g. `us-east-1` for Amazon Bedrock or `us-central1` for Google Vertex AI. Required when `auth_type` is `aws-iam` or `gcp-iam`, and not allowed otherwise.",
			},
			// Since api_key itself is never returned by the API, comparing
			// secret_id across refreshes is how a user detects that the API
			// key has been changed out-of-band.
			"secret_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "An opaque identifier for the secret material backing this provider connection. Not the secret itself.",
			},
			"service_account_email": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The email of the Google Cloud service account to impersonate. Required when `auth_type` is `gcp-iam`, and not allowed otherwise. Never returned by the API, so it cannot be reconciled with the remote state.",
			},
			"updated_at": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "Timestamp (UTC) of when the provider connection was last updated.",
			},
			"workload_provider_id": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "The Google Cloud workload identity provider ID. Required when `auth_type` is `gcp-iam`, and not allowed otherwise. Must be 4 to 32 lowercase letters, digits, or hyphens, starting with a letter. Never returned by the API, so it cannot be reconciled with the remote state.",
				ValidateDiagFunc: validation.ToDiagFunc(validation.StringMatch(aiRuntimeControlGCPIdentifierPattern, "must be 4 to 32 lowercase letters, digits, or hyphens, starting with a letter")),
			},
		},
	}
}

// aiRuntimeControlAuthType treats a missing auth type as `api-key`, the only
// kind of connection that existed before auth types were introduced.
func aiRuntimeControlAuthType(v string) string {
	if v == "" {
		return aiRuntimeControlAuthTypeAPIKey
	}
	return v
}

// aiRuntimeControlAuthFields lists, in a stable order, the arguments whose
// presence depends on auth_type.
var aiRuntimeControlAuthFields = []string{
	"base_url",
	"region",
	"api_key",
	"customer_role_arn",
	"pool_id",
	"workload_provider_id",
	"service_account_email",
	"project_id",
	"project_number",
}

func aiRuntimeControlRequiredAuthFields(authType string) map[string]bool {
	switch authType {
	case aiRuntimeControlAuthTypeAWSIAM:
		return map[string]bool{"region": true, "customer_role_arn": true}
	case aiRuntimeControlAuthTypeGCPIAM:
		return map[string]bool{"region": true, "pool_id": true, "workload_provider_id": true, "service_account_email": true, "project_id": true, "project_number": true}
	default:
		return map[string]bool{"base_url": true, "api_key": true}
	}
}

// The aws-iam and gcp-iam auth types each only work with one provider, which
// the API identifies by the connection name.
func aiRuntimeControlRequiredName(authType string) string {
	switch authType {
	case aiRuntimeControlAuthTypeAWSIAM:
		return "bedrock"
	case aiRuntimeControlAuthTypeGCPIAM:
		return "vertex"
	}
	return ""
}

// aiRuntimeControlAuthErrors checks that exactly the arguments used by
// authType are set. lookup reports whether an argument is set and whether its
// value is known yet; unknown values are skipped, since they may resolve
// either way.
func aiRuntimeControlAuthErrors(authType string, lookup func(key string) (value string, known bool)) error {
	var errs []error

	required := aiRuntimeControlRequiredAuthFields(authType)
	for _, key := range aiRuntimeControlAuthFields {
		value, known := lookup(key)
		if !known {
			continue
		}
		switch {
		case required[key] && value == "":
			errs = append(errs, fmt.Errorf("`%s` is required when `auth_type` is %q", key, authType))
		case !required[key] && value != "":
			errs = append(errs, fmt.Errorf("`%s` is not supported when `auth_type` is %q", key, authType))
		}
	}

	if want := aiRuntimeControlRequiredName(authType); want != "" {
		if name, known := lookup("name"); known && name != want {
			errs = append(errs, fmt.Errorf("`name` must be %q when `auth_type` is %q, got %q", want, authType, name))
		}
	}

	return errors.Join(errs...)
}

// validateAIRuntimeControlProviderConnectionAuth checks the resolved values
// before an API request, since CustomizeDiff skips values unknown at plan time.
func validateAIRuntimeControlProviderConnectionAuth(d *schema.ResourceData) error {
	return aiRuntimeControlAuthErrors(d.Get("auth_type").(string), func(key string) (string, bool) {
		return d.Get(key).(string), true
	})
}

func validateAIRuntimeControlProviderConnectionAuthDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if !d.NewValueKnown("auth_type") {
		return nil
	}
	return aiRuntimeControlAuthErrors(d.Get("auth_type").(string), func(key string) (string, bool) {
		if !d.NewValueKnown(key) {
			return "", false
		}
		return d.Get(key).(string), true
	})
}

func resourceFastlyAIRuntimeControlProviderConnectionCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	if err := validateAIRuntimeControlProviderConnectionAuth(d); err != nil {
		return diag.FromErr(err)
	}

	i := providerconnection.CreateInput{
		Name:                new(d.Get("name").(string)),
		AuthType:            new(d.Get("auth_type").(string)),
		Models:              expandAIRuntimeControlModels(d.Get("models").(*schema.Set)),
		BaseURL:             gofastly.NullString(d.Get("base_url").(string)),
		APIKey:              gofastly.NullString(d.Get("api_key").(string)),
		Region:              gofastly.NullString(d.Get("region").(string)),
		CustomerRoleARN:     gofastly.NullString(d.Get("customer_role_arn").(string)),
		PoolID:              gofastly.NullString(d.Get("pool_id").(string)),
		WorkloadProviderID:  gofastly.NullString(d.Get("workload_provider_id").(string)),
		ServiceAccountEmail: gofastly.NullString(d.Get("service_account_email").(string)),
		ProjectID:           gofastly.NullString(d.Get("project_id").(string)),
		ProjectNumber:       gofastly.NullString(d.Get("project_number").(string)),
	}

	// api_key is deliberately omitted from this log line; do not log the full
	// input struct, as it contains the provider's secret key.
	log.Printf("[DEBUG] CREATE: AI Runtime Control provider connection input: name=%q auth_type=%q base_url=%q region=%q models=%v", gofastly.ToValue(i.Name), gofastly.ToValue(i.AuthType), gofastly.ToValue(i.BaseURL), gofastly.ToValue(i.Region), i.Models)

	pc, err := providerconnection.Create(ctx, conn, &i)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(pc.ID)

	return resourceFastlyAIRuntimeControlProviderConnectionRead(ctx, d, meta)
}

func resourceFastlyAIRuntimeControlProviderConnectionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := providerconnection.GetInput{
		ID: new(d.Id()),
	}

	log.Printf("[DEBUG] REFRESH: AI Runtime Control provider connection input: %#v", i)

	pc, err := providerconnection.Get(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i)
	if err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			log.Printf("[WARN] AI Runtime Control provider connection not found '%s'", d.Id())
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	if err := d.Set("name", pc.Name); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("auth_type", aiRuntimeControlAuthType(pc.AuthType)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("base_url", pc.BaseURL); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("region", pc.Region); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("models", pc.Models); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("secret_id", pc.SecretID); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("created_at", pc.CreatedAt); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("updated_at", pc.UpdatedAt); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFastlyAIRuntimeControlProviderConnectionUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	if err := validateAIRuntimeControlProviderConnectionAuth(d); err != nil {
		return diag.FromErr(err)
	}

	// The API applies a partial update, so only send what actually changed.
	i := providerconnection.UpdateInput{
		ID: new(d.Id()),
	}

	if d.HasChange("base_url") {
		i.BaseURL = new(d.Get("base_url").(string))
	}
	if d.HasChange("api_key") {
		i.APIKey = new(d.Get("api_key").(string))
	}
	if d.HasChange("models") {
		i.Models = expandAIRuntimeControlModels(d.Get("models").(*schema.Set))
	}
	if d.HasChange("region") {
		i.Region = new(d.Get("region").(string))
	}
	if d.HasChange("customer_role_arn") {
		i.CustomerRoleARN = new(d.Get("customer_role_arn").(string))
	}
	// The API rejects a partial update of the gcp-iam credentials, so send
	// all of them if any changed.
	if d.HasChanges("pool_id", "workload_provider_id", "service_account_email", "project_id", "project_number") {
		i.PoolID = new(d.Get("pool_id").(string))
		i.WorkloadProviderID = new(d.Get("workload_provider_id").(string))
		i.ServiceAccountEmail = new(d.Get("service_account_email").(string))
		i.ProjectID = new(d.Get("project_id").(string))
		i.ProjectNumber = new(d.Get("project_number").(string))
	}

	// api_key is deliberately omitted from this log line; do not log the full
	// input struct, as it contains the provider's secret key.
	log.Printf("[DEBUG] UPDATE: AI Runtime Control provider connection input: id=%q base_url=%q region=%q models=%v", gofastly.ToValue(i.ID), gofastly.ToValue(i.BaseURL), gofastly.ToValue(i.Region), i.Models)

	if _, err := providerconnection.Update(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i); err != nil {
		return diag.FromErr(err)
	}

	return resourceFastlyAIRuntimeControlProviderConnectionRead(ctx, d, meta)
}

func resourceFastlyAIRuntimeControlProviderConnectionDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	i := providerconnection.DeleteInput{
		ID: new(d.Id()),
	}

	log.Printf("[DEBUG] DELETE: AI Runtime Control provider connection input: %#v", i)

	if err := providerconnection.Delete(gofastly.NewContextForResourceID(ctx, d.Id()), conn, &i); err != nil {
		if e, ok := err.(*gofastly.HTTPError); ok && e.IsNotFound() {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}

func expandAIRuntimeControlModels(s *schema.Set) []string {
	models := make([]string, 0, s.Len())
	for _, m := range s.List() {
		models = append(models, m.(string))
	}
	return models
}
