package fastly

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/scope"
	"github.com/fastly/go-fastly/v19/fastly/ngwaf/v1/signals"
)

func TestAccFastlyNGWAFAccountSignal_basic(t *testing.T) {
	signalName := fmt.Sprintf("Signal Test %s", acctest.RandString(5))
	signalDescription := fmt.Sprintf("Account Signal %s", acctest.RandString(5))
	updatedDescription := signalDescription + " updated"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckNGWAFAccountSignalDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccNGWAFAccountSignalConfig(signalName, signalDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "description", signalDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "name", signalName),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.#", "1"),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.0", "*"),
				),
			},
			{
				// Deprecated explicit wildcard still works without a diff.
				Config: testAccNGWAFAccountSignalConfigAppliesTo(signalName, updatedDescription, `["*"]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "description", updatedDescription),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "name", signalName),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.0", "*"),
				),
			},
			{
				// Legacy workspace IDs are ignored by the API; the post-apply
				// plan check fails if this leaves a perpetual diff.
				Config: testAccNGWAFAccountSignalConfigWorkspaceAppliesTo(signalName, updatedDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.#", "1"),
					resource.TestCheckResourceAttr("fastly_ngwaf_account_signal.example", "applies_to.0", "*"),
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

func TestWarnAccountSignalAppliesToNotWildcard(t *testing.T) {
	if diags := warnAccountSignalAppliesToNotWildcard("*", nil); len(diags) != 0 {
		t.Fatalf("expected no diagnostics for wildcard, got %v", diags)
	}

	diags := warnAccountSignalAppliesToNotWildcard("workspace-123", nil)
	if len(diags) != 1 || diags[0].Severity != diag.Warning {
		t.Fatalf("expected a single warning for a workspace ID, got %v", diags)
	}
}

func testAccNGWAFAccountSignalConfig(name, description string) string {
	return fmt.Sprintf(`
resource "fastly_ngwaf_account_signal" "example" {
  name        = "%s"
  description = "%s"
}
`, name, description)
}

func testAccNGWAFAccountSignalConfigAppliesTo(name, description, appliesTo string) string {
	return fmt.Sprintf(`
resource "fastly_ngwaf_account_signal" "example" {
  applies_to  = %s
  name        = "%s"
  description = "%s"
}
`, appliesTo, name, description)
}

func testAccNGWAFAccountSignalConfigWorkspaceAppliesTo(name, description string) string {
	return fmt.Sprintf(`
resource "fastly_ngwaf_workspace" "example" {
  name        = "tf_%[1]s"
  description = "Test NGWAF Workspace %[1]s"
  mode        = "block"

  attack_signal_thresholds {}
}
`, acctest.RandString(8)) + testAccNGWAFAccountSignalConfigAppliesTo(name, description, "[fastly_ngwaf_workspace.example.id]")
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
