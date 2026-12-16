package fastly

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

// Omitting applies_to produces no diagnostics. Lists the provider accepted
// before, including workspace IDs that never narrowed the signal, still
// validate with only a deprecation warning. An empty list still fails the
// original one-item minimum, and unknown values are validated once known.
func TestNGWAFAccountSignalValidateAppliesTo(t *testing.T) {
	type outcome int
	const (
		accepted outcome = iota
		deprecated
		deferred
		tooFewItems
	)

	p := Provider()
	r := p.ResourcesMap["fastly_ngwaf_account_signal"]
	unknown := cty.UnknownVal(cty.String)

	for _, tc := range []struct {
		name      string
		appliesTo cty.Value
		want      outcome
	}{
		{name: "omitted", appliesTo: cty.NullVal(cty.List(cty.String)), want: accepted},
		{name: "wildcard", appliesTo: ngwafStringList("*"), want: deprecated},
		{name: "workspace ID", appliesTo: ngwafStringList("ws-1"), want: deprecated},
		{name: "multiple workspace IDs", appliesTo: ngwafStringList("ws-1", "ws-2"), want: deprecated},
		{name: "wildcard and workspace ID", appliesTo: ngwafStringList("*", "ws-1"), want: deprecated},
		{name: "duplicate wildcard", appliesTo: ngwafStringList("*", "*"), want: deprecated},
		{name: "padded wildcard", appliesTo: ngwafStringList(" * "), want: deprecated},
		{name: "unknown list", appliesTo: cty.UnknownVal(cty.List(cty.String)), want: deferred},
		{name: "unknown element", appliesTo: cty.ListVal([]cty.Value{unknown}), want: deferred},
		{name: "unknown element and workspace ID", appliesTo: cty.ListVal([]cty.Value{unknown, cty.StringVal("ws-1")}), want: deferred},
		{name: "empty", appliesTo: ngwafStringList(), want: tooFewItems},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := ngwafConfigValue(r, map[string]cty.Value{
				"name":       cty.StringVal("Signal Test"),
				"applies_to": tc.appliesTo,
			})
			// The SDK's ValidateResourceTypeConfig validates the shimmed configuration.
			diags := p.ValidateResource("fastly_ngwaf_account_signal", terraform.NewResourceConfigShimmed(config, r.CoreConfigSchema()))

			var errs diag.Diagnostics
			for _, d := range diags {
				if d.Severity == diag.Error {
					errs = append(errs, d)
				}
			}

			switch tc.want {
			case accepted:
				if len(diags) != 0 {
					t.Fatalf("expected no diagnostics, got %#v", diags)
				}
			case deprecated:
				if len(diags) != 1 || diags[0].Severity != diag.Warning || diags[0].Summary != "Argument is deprecated" ||
					!strings.Contains(diags[0].Detail, "Omit `applies_to`") || !strings.Contains(diags[0].Detail, "fastly_ngwaf_workspace_signal") {
					t.Fatalf("expected only the applies_to deprecation warning, got %#v", diags)
				}
			case deferred:
				if len(errs) != 0 {
					t.Fatalf("expected no errors, got %#v", errs)
				}
			case tooFewItems:
				if len(errs) != 1 || !errs[0].AttributePath.Equals(cty.GetAttrPath("applies_to")) {
					t.Fatalf("expected one applies_to error, got %#v", errs)
				}
			}
		})
	}
}

// An account signal without applies_to is created, refreshed, updated,
// imported and deleted through the account-wide API, with the computed scope
// ["*"] and no diff after each step.
func TestNGWAFAccountSignalWithoutAppliesTo(t *testing.T) {
	h := newNGWAFSignalTest(t, "fastly_ngwaf_account_signal")
	config := func(description string) cty.Value {
		return ngwafConfigValue(h.r, map[string]cty.Value{
			"name":        cty.StringVal("Signal Test"),
			"description": cty.StringVal(description),
		})
	}

	plan := h.plan(&terraform.InstanceState{}, config("first"))
	if a := plan.Attributes["applies_to.#"]; a == nil || !a.NewComputed {
		t.Fatalf("expected applies_to to be known after apply, got %#v", a)
	}
	state := h.apply(&terraform.InstanceState{}, plan)
	signalPath := "/ngwaf/v1/signals/" + state.ID
	h.requireRequests("POST /ngwaf/v1/signals", "GET "+signalPath)
	h.requireAttributes(state, map[string]string{
		"applies_to.#": "1",
		"applies_to.0": "*",
		"name":         "Signal Test",
		"description":  "first",
		"reference_id": "corp.signal-1",
	})
	h.requireNoChanges(h.plan(state, config("first")))

	state = h.refresh(state)
	h.requireRequests("GET " + signalPath)
	h.requireNoChanges(h.plan(state, config("first")))

	plan = h.plan(state, config("second"))
	if plan.RequiresNew() {
		t.Fatalf("expected an in-place update, got %#v", plan.Attributes)
	}
	state = h.apply(state, plan)
	h.requireRequests("PATCH "+signalPath, "GET "+signalPath)
	h.requireAttributes(state, map[string]string{"description": "second", "applies_to.#": "1", "applies_to.0": "*"})
	h.requireNoChanges(h.plan(state, config("second")))

	imported := h.importID(state.ID)
	h.requireRequests("GET " + signalPath)
	if d := cmp.Diff(state.Attributes, imported.Attributes); d != "" {
		t.Errorf("imported state differs from managed state (-managed +imported):\n%s", d)
	}
	h.requireNoChanges(h.plan(imported, config("second")))

	if state = h.apply(state, &terraform.InstanceDiff{Destroy: true}); state != nil {
		t.Fatalf("expected no state after delete, got %#v", state)
	}
	h.requireRequests("DELETE " + signalPath)
}

// Removing a deprecated applies_to = ["*"] assignment from a managed account
// signal neither replaces the signal nor leaves a diff, before or after a
// refresh. Values that are unknown at plan time never replace it either.
func TestNGWAFAccountSignalRemoveWildcardAppliesTo(t *testing.T) {
	h := newNGWAFSignalTest(t, "fastly_ngwaf_account_signal")
	config := func(appliesTo cty.Value) cty.Value {
		return ngwafConfigValue(h.r, map[string]cty.Value{
			"name":        cty.StringVal("Signal Test"),
			"description": cty.StringVal("example"),
			"applies_to":  appliesTo,
		})
	}
	wildcard := config(ngwafStringList("*"))
	omitted := config(cty.NullVal(cty.List(cty.String)))

	state := h.create(wildcard)
	signalPath := "/ngwaf/v1/signals/" + state.ID
	h.requireRequests("POST /ngwaf/v1/signals", "GET "+signalPath)
	h.requireAttributes(state, map[string]string{"applies_to.#": "1", "applies_to.0": "*"})
	h.requireNoChanges(h.plan(state, omitted))

	state = h.refresh(state)
	h.requireRequests("GET " + signalPath)
	h.requireAttributes(state, map[string]string{"applies_to.#": "1", "applies_to.0": "*"})
	h.requireNoChanges(h.plan(state, omitted))
	h.requireNoChanges(h.plan(state, wildcard))

	for _, tc := range []struct {
		name      string
		appliesTo cty.Value
	}{
		{name: "unknown list", appliesTo: cty.UnknownVal(cty.List(cty.String))},
		{name: "unknown element", appliesTo: cty.ListVal([]cty.Value{cty.UnknownVal(cty.String)})},
	} {
		if plan := h.plan(state, config(tc.appliesTo)); plan.RequiresNew() {
			t.Errorf("%s: expected no replacement, got %#v", tc.name, plan.Attributes)
		}
	}
}

// Workspace IDs in applies_to never narrowed an account signal and still do
// not. Such configurations keep working, but requests stay account-wide, state
// keeps the API's ["*"], and the difference from the configuration is planned
// as an in-place update rather than hidden.
func TestNGWAFAccountSignalWorkspaceIDsDoNotNarrowScope(t *testing.T) {
	h := newNGWAFSignalTest(t, "fastly_ngwaf_account_signal")
	config := ngwafConfigValue(h.r, map[string]cty.Value{
		"name":       cty.StringVal("Signal Test"),
		"applies_to": ngwafStringList("ws-1"),
	})

	state := h.create(config)
	signalPath := "/ngwaf/v1/signals/" + state.ID
	h.requireRequests("POST /ngwaf/v1/signals", "GET "+signalPath)
	h.requireAttributes(state, map[string]string{"applies_to.#": "1", "applies_to.0": "*"})

	plan := h.plan(state, config)
	if a := plan.Attributes["applies_to.0"]; a == nil || a.Old != "*" || a.New != "ws-1" || plan.RequiresNew() {
		t.Fatalf("expected an in-place update from the API's [\"*\"] to the configured workspace ID, got %#v", plan.Attributes)
	}
	state = h.apply(state, plan)
	h.requireRequests("PATCH "+signalPath, "GET "+signalPath)
	h.requireAttributes(state, map[string]string{"applies_to.#": "1", "applies_to.0": "*"})
}

func TestAccFastlyNGWAFAccountSignal_basic(t *testing.T) {
	signalName := fmt.Sprintf("Signal Test %s", acctest.RandString(5))
	signalDescription := fmt.Sprintf("Account Signal %s", acctest.RandString(5))
	updatedDescription := signalDescription + " updated"

	var signalID string
	sameSignal := func(s *terraform.State) error {
		id := s.RootModule().Resources["fastly_ngwaf_account_signal.example"].Primary.ID
		if signalID != "" && id != signalID {
			return fmt.Errorf("NGWAF account signal was replaced: ID changed from %s to %s", signalID, id)
		}
		signalID = id
		return nil
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckNGWAFAccountSignalDestroy,
		Steps: []resource.TestStep{
			{
				// Configurations that still set the deprecated applies_to = ["*"] keep working.
				Config: testAccNGWAFAccountSignalConfig(signalName, signalDescription, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "description", signalDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "name", signalName),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.#", "1"),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.0", "*"),
					sameSignal,
				),
			},
			{
				// Removing applies_to updates the same signal in place.
				Config: testAccNGWAFAccountSignalConfig(signalName, updatedDescription, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "description", updatedDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "name", signalName),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.#", "1"),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.0", "*"),
					sameSignal,
				),
			},
			{
				ResourceName:      "fastly_ngwaf_account_signal.example",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					signal := s.RootModule().Resources["fastly_ngwaf_account_signal.example"]
					return signal.Primary.ID, nil
				},
			},
		},
	})
}

func testAccNGWAFAccountSignalConfig(name, description string, wildcardAppliesTo bool) string {
	appliesTo := ""
	if wildcardAppliesTo {
		appliesTo = `applies_to  = ["*"]`
	}

	return fmt.Sprintf(`
resource "fastly_ngwaf_account_signal" "example" {
  %s
  name        = "%s"
  description = "%s"
}
`, appliesTo, name, description)
}

func testAccCheckNGWAFAccountSignalDestroy(s *terraform.State) error {
	conn := testAccProvider.Meta().(*APIClient).conn

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fastly_ngwaf_account_signal" {
			continue
		}

		_, err := signals.Get(context.TODO(), conn, &signals.GetInput{
			SignalID: &rs.Primary.ID,
			Scope: &scope.Scope{
				Type:      scope.ScopeTypeAccount,
				AppliesTo: []string{"*"},
			},
		})
		if err == nil {
			return fmt.Errorf("NGWAF account signal %s still exists", rs.Primary.ID)
		}
	}

	return nil
}
