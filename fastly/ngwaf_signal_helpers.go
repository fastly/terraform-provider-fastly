package fastly

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

// resourceFastlyNGWAFSignalBase returns the schema and operations shared by
// signal resources. scopeType selects the API scope of every operation, so
// it never has to be inferred from configuration or state.
func resourceFastlyNGWAFSignalBase(scopeType scope.Type) *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Fastly Next-Gen WAF signal.",
		CreateContext: func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
			return resourceFastlyNGWAFSignalCreate(ctx, d, meta.(*APIClient).conn, scopeType)
		},
		ReadContext: func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
			return resourceFastlyNGWAFSignalRead(ctx, d, meta.(*APIClient).conn, scopeType)
		},
		UpdateContext: func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
			return resourceFastlyNGWAFSignalUpdate(ctx, d, meta.(*APIClient).conn, scopeType)
		},
		DeleteContext: func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
			return resourceFastlyNGWAFSignalDelete(ctx, d, meta.(*APIClient).conn, scopeType)
		},
		Importer: customNGWAFScopeImporter(scopeType, "signal"),
		Schema: map[string]*schema.Schema{
			"description": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The description of the signal.",
				ValidateFunc: validation.StringLenBetween(0, 140),
			},
			"name": {
				Type:         schema.TypeString,
				ForceNew:     true,
				Required:     true,
				Description:  "The name of the signal. Special characters and periods are not accepted.",
				ValidateFunc: validation.StringLenBetween(3, 128),
			},
			"reference_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The generated reference ID of the signal.",
			},
		},
	}
}

// resolveNGWAFSignalScope returns the API scope for a signal resource of the
// given scope type. Account signals always apply to all workspaces in the
// account, so their scope never depends on the deprecated applies_to
// attribute, which is unknown during the first apply when it is omitted.
func resolveNGWAFSignalScope(ctx context.Context, d *schema.ResourceData, scopeType scope.Type) (*resolvedScope, error) {
	if scopeType == scope.ScopeTypeAccount {
		return &resolvedScope{
			scope: &scope.Scope{Type: scope.ScopeTypeAccount, AppliesTo: []string{"*"}},
			ctx:   ctx,
		}, nil
	}

	return resolveScopeAndContext(ctx, d)
}

func flattenNGWAFSignalResponse(d *schema.ResourceData, signal *signals.Signal) error {
	if signal == nil {
		return fmt.Errorf("cannot flatten nil signal")
	}
	if signal.Scope.Type == "" || len(signal.Scope.AppliesTo) == 0 {
		return fmt.Errorf("invalid signal scope: type or applies_to is missing")
	}

	s := signal.Scope

	// Convert the string type to scope.Type for comparison with scope constants.
	t := scope.Type(s.Type)

	switch t {
	case scope.ScopeTypeWorkspace:
		if len(s.AppliesTo) == 0 {
			return fmt.Errorf("workspace scope is missing applies_to ID")
		}
		if err := d.Set("workspace_id", s.AppliesTo[0]); err != nil {
			return fmt.Errorf("error setting workspace_id: %w", err)
		}

	case scope.ScopeTypeAccount:
		if err := d.Set("applies_to", s.AppliesTo); err != nil {
			return fmt.Errorf("error setting applies_to: %w", err)
		}

	default:
		return fmt.Errorf("unknown scope type: %q", s.Type)
	}

	if err := d.Set("description", signal.Description); err != nil {
		return fmt.Errorf("error setting description: %w", err)
	}
	if err := d.Set("name", signal.Name); err != nil {
		return fmt.Errorf("error setting name: %w", err)
	}
	if err := d.Set("reference_id", signal.ReferenceID); err != nil {
		return fmt.Errorf("error setting reference_id: %w", err)
	}

	return nil
}
