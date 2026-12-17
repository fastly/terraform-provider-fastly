package fastly

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

func resourceFastlyNGWAFWorkspaceSignal() *schema.Resource {
	r := resourceFastlyNGWAFSignalBase()

	r.Importer = customNGWAFScopeImporter(scope.ScopeTypeWorkspace, "signal")

	r.Schema["workspace_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The ID of the workspace.",
	}

	return r
}

func resourceFastlyNGWAFAccountSignal() *schema.Resource {
	r := resourceFastlyNGWAFSignalBase()

	r.Importer = customNGWAFScopeImporter(scope.ScopeTypeAccount, "signal")

	// Account signals always apply to all workspaces; the API ignores any scope sent on create.
	r.Schema["applies_to"] = &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MinItems:    1,
		Deprecated:  "The `applies_to` attribute is deprecated and will be removed in a future major release. Account signals always apply to all workspaces; remove this attribute from your configuration.",
		Description: "Always `[\"*\"]`; account signals apply to all workspaces. Setting this attribute is deprecated, and values other than `*` are ignored.",
		// The API always stores ["*"], so configured values can never converge.
		// This field is now marked as suppressed as the previous description
		// incorrectly noted that this attribute could intake workspace IDs.
		DiffSuppressFunc: suppressAccountSignalAppliesToDiff,
		Elem: &schema.Schema{
			Type:             schema.TypeString,
			ValidateDiagFunc: warnAccountSignalAppliesToNotWildcard,
		},
	}

	return r
}

func suppressAccountSignalAppliesToDiff(_, _, _ string, d *schema.ResourceData) bool {
	old, _ := d.GetChange("applies_to")
	l, ok := old.([]any)
	return ok && len(l) == 1 && l[0] == "*"
}

// warnAccountSignalAppliesToNotWildcard warns instead of erroring so existing
// configs keep applying until applies_to is removed in a major release.
func warnAccountSignalAppliesToNotWildcard(v any, path cty.Path) diag.Diagnostics {
	if s, ok := v.(string); ok && s == "*" {
		return nil
	}
	return diag.Diagnostics{{
		Severity:      diag.Warning,
		Summary:       "Ignored applies_to value",
		Detail:        fmt.Sprintf("Account signals always apply to all workspaces; the value %q is ignored by the API. Remove applies_to, or use fastly_ngwaf_workspace_signal to scope a signal to a single workspace.", v),
		AttributePath: path,
	}}
}

func resourceFastlyNGWAFSignalCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	// Default applies_to so the scope helpers resolve account scope.
	if _, hasWorkspaceID := d.GetOk("workspace_id"); !hasWorkspaceID {
		if _, hasAppliesTo := d.GetOk("applies_to"); !hasAppliesTo {
			if err := d.Set("applies_to", []string{"*"}); err != nil {
				return diag.FromErr(fmt.Errorf("failed to set applies_to during create: %w", err))
			}
		}
	}

	conn := meta.(*APIClient).conn

	rsc, err := resolveScopeAndContext(ctx, d)
	if err != nil {
		return diag.FromErr(err)
	}

	i := &signals.CreateInput{
		Description: new(d.Get("description").(string)),
		Name:        new(d.Get("name").(string)),
		Scope:       rsc.scope,
	}

	log.Printf("[DEBUG] CREATE: NGWAF %s signal input: %#v", rsc.scope.Type, i)

	r, err := signals.Create(rsc.ctx, conn, i)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(r.SignalID)

	return resourceFastlyNGWAFSignalRead(ctx, d, meta)
}

func resourceFastlyNGWAFSignalRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveScopeAndContext(ctx, d)
	if err != nil {
		return diag.FromErr(err)
	}

	i := &signals.GetInput{
		SignalID: new(d.Id()),
		Scope:    rsc.scope,
	}

	log.Printf("[DEBUG] REFRESH: NGWAF %s signal input: %#v", rsc.scope.Type, i)

	r, err := signals.Get(rsc.ctx, conn, i)
	if err != nil {
		return diag.FromErr(err)
	}

	if err := flattenNGWAFSignalResponse(d, r); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFastlyNGWAFSignalUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveScopeAndContext(ctx, d)
	if err != nil {
		return diag.FromErr(err)
	}

	i := &signals.UpdateInput{
		Description: new(d.Get("description").(string)),
		SignalID:    new(d.Id()),
		Scope:       rsc.scope,
	}

	log.Printf("[DEBUG] UPDATE: NGWAF %s signal input: %#v", rsc.scope.Type, i)

	_, err = signals.Update(rsc.ctx, conn, i)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceFastlyNGWAFSignalRead(ctx, d, meta)
}

func resourceFastlyNGWAFSignalDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveScopeAndContext(ctx, d)
	if err != nil {
		return diag.FromErr(err)
	}

	i := &signals.DeleteInput{
		SignalID: new(d.Id()),
		Scope:    rsc.scope,
	}

	log.Printf("[DEBUG] DELETE: NGWAF %s signal scope type: %#v", rsc.scope.Type, i.Scope.Type)
	log.Printf("[DEBUG] DELETE: NGWAF %s signal scope applies to: %#v", rsc.scope.Type, i.Scope.AppliesTo)
	log.Printf("[DEBUG] DELETE: NGWAF %s signal ID: %s", rsc.scope.Type, d.Id())

	err = signals.Delete(rsc.ctx, conn, i)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId("")

	return nil
}
