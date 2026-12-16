package fastly

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

func resourceFastlyNGWAFWorkspaceSignal() *schema.Resource {
	r := resourceFastlyNGWAFSignalBase(scope.ScopeTypeWorkspace)

	r.Importer = customNGWAFScopeImporter(scope.ScopeTypeWorkspace, "signal")

	r.Schema["workspace_id"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The ID of the workspace.",
	}

	return r
}

func resourceFastlyNGWAFAccountSignal() *schema.Resource {
	r := resourceFastlyNGWAFSignalBase(scope.ScopeTypeAccount)

	r.Importer = customNGWAFScopeImporter(scope.ScopeTypeAccount, "signal")

	r.Schema["applies_to"] = &schema.Schema{
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MinItems:    1,
		Deprecated:  "Omit `applies_to`. Account signals always apply to all workspaces in the account. To apply a signal to only some workspaces, create a `fastly_ngwaf_workspace_signal` in each of them.",
		Description: "The workspaces to which the signal applies. This value is always `[\"*\"]`, meaning all workspaces in the account.",
		Elem: &schema.Schema{
			Type: schema.TypeString,
		},
	}

	return r
}

func resourceFastlyNGWAFSignalCreate(ctx context.Context, d *schema.ResourceData, meta any, scopeType scope.Type) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveNGWAFSignalScope(ctx, d, scopeType)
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

	return resourceFastlyNGWAFSignalRead(ctx, d, meta, scopeType)
}

func resourceFastlyNGWAFSignalRead(ctx context.Context, d *schema.ResourceData, meta any, scopeType scope.Type) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveNGWAFSignalScope(ctx, d, scopeType)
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

func resourceFastlyNGWAFSignalUpdate(ctx context.Context, d *schema.ResourceData, meta any, scopeType scope.Type) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveNGWAFSignalScope(ctx, d, scopeType)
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

	return resourceFastlyNGWAFSignalRead(ctx, d, meta, scopeType)
}

func resourceFastlyNGWAFSignalDelete(ctx context.Context, d *schema.ResourceData, meta any, scopeType scope.Type) diag.Diagnostics {
	conn := meta.(*APIClient).conn

	rsc, err := resolveNGWAFSignalScope(ctx, d, scopeType)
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
