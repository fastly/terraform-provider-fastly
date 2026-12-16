package fastly

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/stretchr/testify/require"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

func TestFlattenNGWAFSignalResponse(t *testing.T) {
	schemaMap := resourceFastlyNGWAFWorkspaceSignal().Schema
	d := schema.TestResourceDataRaw(t, schemaMap, map[string]any{})

	signal := &signals.Signal{
		Description: "Terraform Signal Unit Test Signal",
		Name:        "Signal Unit Test",
		SignalID:    "example-signal-id",
		Scope: signals.Scope{
			Type:      "workspace",
			AppliesTo: []string{"workspace-123"},
		},
	}

	require.NoError(t, flattenNGWAFSignalResponse(d, signal), "flattenNGWAFSignalResponse should not error")

	// Simple value checks
	require.Equal(t, "Terraform Signal Unit Test Signal", d.Get("description"))
	require.Equal(t, "Signal Unit Test", d.Get("name"))
	require.Equal(t, "workspace-123", d.Get("workspace_id"))
}

// Workspace signals keep using the workspace-scoped API for every operation,
// including import by "workspace_id/signal_id".
func TestNGWAFWorkspaceSignalLifecycle(t *testing.T) {
	h := newNGWAFSignalTest(t, "fastly_ngwaf_workspace_signal")
	config := func(description string) cty.Value {
		return ngwafConfigValue(h.r, map[string]cty.Value{
			"workspace_id": cty.StringVal("ws-1"),
			"name":         cty.StringVal("Signal Test"),
			"description":  cty.StringVal(description),
		})
	}

	state := h.create(config("first"))
	signalPath := "/ngwaf/v1/workspaces/ws-1/signals/" + state.ID
	h.requireRequests("POST /ngwaf/v1/workspaces/ws-1/signals", "GET "+signalPath)
	h.requireAttributes(state, map[string]string{
		"workspace_id": "ws-1",
		"name":         "Signal Test",
		"description":  "first",
		"reference_id": "corp.signal-1",
	})
	h.requireNoChanges(h.plan(state, config("first")))

	plan := h.plan(state, config("second"))
	if plan.RequiresNew() {
		t.Fatalf("expected an in-place update, got %#v", plan.Attributes)
	}
	state = h.apply(state, plan)
	h.requireRequests("PATCH "+signalPath, "GET "+signalPath)
	h.requireAttributes(state, map[string]string{"description": "second"})

	imported := h.importID("ws-1/" + state.ID)
	h.requireRequests("GET " + signalPath)
	if d := cmp.Diff(state.Attributes, imported.Attributes); d != "" {
		t.Errorf("imported state differs from managed state (-managed +imported):\n%s", d)
	}

	if state = h.apply(state, &terraform.InstanceDiff{Destroy: true}); state != nil {
		t.Fatalf("expected no state after delete, got %#v", state)
	}
	h.requireRequests("DELETE " + signalPath)
}

// A workspace signal without a workspace ID fails instead of falling back to
// the account-wide API.
func TestNGWAFWorkspaceSignalWithoutWorkspaceID(t *testing.T) {
	h := newNGWAFSignalTest(t, "fastly_ngwaf_workspace_signal")
	ctx := context.Background()
	config := func(description string) cty.Value {
		return ngwafConfigValue(h.r, map[string]cty.Value{
			"workspace_id": cty.StringVal(""),
			"name":         cty.StringVal("Signal Test"),
			"description":  cty.StringVal(description),
		})
	}
	state := &terraform.InstanceState{
		ID: "signal-1",
		Attributes: map[string]string{
			"id":           "signal-1",
			"workspace_id": "",
			"name":         "Signal Test",
			"description":  "first",
		},
	}

	if _, diags := h.r.Apply(ctx, &terraform.InstanceState{}, h.plan(&terraform.InstanceState{}, config("first")), h.p.Meta()); !diags.HasError() {
		t.Error("expected create to fail")
	}
	if _, diags := h.r.RefreshWithoutUpgrade(ctx, state, h.p.Meta()); !diags.HasError() {
		t.Error("expected read to fail")
	}
	if _, diags := h.r.Apply(ctx, state, h.plan(state, config("second")), h.p.Meta()); !diags.HasError() {
		t.Error("expected update to fail")
	}
	if _, diags := h.r.Apply(ctx, state, &terraform.InstanceDiff{Destroy: true}, h.p.Meta()); !diags.HasError() {
		t.Error("expected delete to fail")
	}
	h.requireRequests()
}

func TestAccFastlyNGWAFWorkspaceSignal_basic(t *testing.T) {
	workspaceName := fmt.Sprintf("Test WAF Workspace %s", acctest.RandString(5))
	signalDescription := fmt.Sprintf("Terraform Signal Test %s", acctest.RandString(5))
	signalName := fmt.Sprintf("Signal Test %s", acctest.RandString(5))
	updatedSignalDescription := signalDescription + " updated"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckNGWAFWorkspaceSignalDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccNGWAFWorkspaceSignalConfig(workspaceName, signalDescription, signalName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_workspace.example", "name", workspaceName),
					resource.TestCheckResourceAttr("fastly_ngwaf_workspace_signal.example", "description", signalDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_workspace_signal.example", "name", signalName),
				),
			},
			{
				Config: testAccNGWAFWorkspaceSignalConfig(workspaceName, updatedSignalDescription, signalName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_workspace_signal.example", "description", updatedSignalDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_workspace_signal.example", "name", signalName),
				),
			},
			{
				ResourceName:      "fastly_ngwaf_workspace_signal.example",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					signal := s.RootModule().Resources["fastly_ngwaf_workspace_signal.example"]
					workspace := s.RootModule().Resources["fastly_ngwaf_workspace.example"]
					return fmt.Sprintf("%s/%s", workspace.Primary.ID, signal.Primary.ID), nil
				},
			},
		},
	})
}

func testAccCheckNGWAFWorkspaceSignalDestroy(s *terraform.State) error {
	conn := testAccProvider.Meta().(*APIClient).conn

	var wsID string
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fastly_ngwaf_workspace" {
			continue
		}

		wsID = rs.Primary.ID
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fastly_ngwaf_workspace_signal" {
			continue
		}

		_, err := signals.Get(context.TODO(), conn, &signals.GetInput{
			SignalID: &rs.Primary.ID,
			Scope: &scope.Scope{
				Type:      scope.ScopeTypeWorkspace,
				AppliesTo: []string{wsID},
			},
		})
		if err == nil {
			return fmt.Errorf("NGWAF account signal %s still exists", rs.Primary.ID)
		}
	}

	return nil
}

func testAccNGWAFWorkspaceSignalConfig(workspaceName, signalDescription, signalName string) string {
	return fmt.Sprintf(`
resource "fastly_ngwaf_workspace" "example" {
  name                            = "%s"
  description                     = "Test NGWAF Workspace"
  mode                            = "block"
  ip_anonymization                = "hashed"
  client_ip_headers               = ["X-Forwarded-For", "X-Real-IP"]
  default_blocking_response_code = 429

  attack_signal_thresholds {}
}

resource "fastly_ngwaf_workspace_signal" "example" {
  workspace_id     = fastly_ngwaf_workspace.example.id
  description      = "%s"
  name             = "%s"
}
`, workspaceName, signalDescription, signalName)
}
