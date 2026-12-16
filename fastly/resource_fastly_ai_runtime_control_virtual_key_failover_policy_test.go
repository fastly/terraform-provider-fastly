package fastly

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
)

func TestAccFastlyAIRuntimeControlVirtualKeyFailoverPolicy_basic(t *testing.T) {
	name := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	resourceName := "fastly_ai_runtime_control_virtual_key_failover_policy.foo"
	keyName := "fastly_ai_runtime_control_virtual_key.foo"
	primary := "fastly_ai_runtime_control_provider_connection.primary"
	fallback := "fastly_ai_runtime_control_provider_connection.fallback"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy: func(s *terraform.State) error {
			if err := testAccCheckAIRuntimeControlVirtualKeyDestroy(s); err != nil {
				return err
			}
			return testAccCheckAIRuntimeControlProviderConnectionDestroy(s)
		},
		Steps: []resource.TestStep{
			{
				// Every key starts with a default policy, before this
				// resource manages it.
				Config: testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig(name, ""),
				Check:  testAccCheckAIRuntimeControlFailoverPolicyRemote(nil, true, true, true),
			},
			{
				// Omitted triggers must match the API defaults.
				Config: testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig(name, `
resource "fastly_ai_runtime_control_virtual_key_failover_policy" "foo" {
  key_id = fastly_ai_runtime_control_virtual_key.foo.id

  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.primary.id
  }
  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.fallback.id
  }
}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "key_id", keyName, "id"),
					resource.TestCheckResourceAttr(resourceName, "target.#", "2"),
					resource.TestCheckResourceAttrPair(resourceName, "target.0.provider_connection_id", primary, "id"),
					resource.TestCheckResourceAttrPair(resourceName, "target.1.provider_connection_id", fallback, "id"),
					resource.TestCheckResourceAttr(resourceName, "timeout_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "rate_limit_429_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "server_error_5xx_enabled", "true"),
					testAccCheckAIRuntimeControlFailoverPolicyRemote([]string{primary, fallback}, true, true, true),
				),
			},
			{
				// Reordering the targets swaps the primary connection.
				Config: testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig(name, `
resource "fastly_ai_runtime_control_virtual_key_failover_policy" "foo" {
  key_id = fastly_ai_runtime_control_virtual_key.foo.id

  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.fallback.id
  }
  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.primary.id
  }

  timeout_enabled          = false
  server_error_5xx_enabled = false
}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "target.0.provider_connection_id", fallback, "id"),
					resource.TestCheckResourceAttrPair(resourceName, "target.1.provider_connection_id", primary, "id"),
					resource.TestCheckResourceAttr(resourceName, "timeout_enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "rate_limit_429_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "server_error_5xx_enabled", "false"),
					testAccCheckAIRuntimeControlFailoverPolicyRemote([]string{fallback, primary}, false, true, false),
				),
			},
			{
				// Removing a connection along with its target block must
				// update the policy before the connection is deleted.
				Config: testAccAIRuntimeControlVirtualKeyFailoverPolicyPrimaryOnlyConfig(name, `
resource "fastly_ai_runtime_control_virtual_key_failover_policy" "foo" {
  key_id = fastly_ai_runtime_control_virtual_key.foo.id

  target {
    provider_connection_id = fastly_ai_runtime_control_provider_connection.primary.id
  }

  rate_limit_429_enabled = false
}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "target.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "target.0.provider_connection_id", primary, "id"),
					resource.TestCheckResourceAttr(resourceName, "rate_limit_429_enabled", "false"),
					testAccCheckAIRuntimeControlFailoverPolicyRemote([]string{primary}, true, false, true),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Destroying only the policy must reset it to the defaults.
				Config: testAccAIRuntimeControlVirtualKeyFailoverPolicyPrimaryOnlyConfig(name, ""),
				Check:  testAccCheckAIRuntimeControlFailoverPolicyRemote(nil, true, true, true),
			},
		},
	})
}

func TestAccFastlyAIRuntimeControlVirtualKeyFailoverPolicy_unknownTarget(t *testing.T) {
	name := fmt.Sprintf("tf-test-%s", acctest.RandString(10))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlVirtualKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name          = "%s"
  provider_name = "Anthropic"
}

resource "fastly_ai_runtime_control_virtual_key_failover_policy" "foo" {
  key_id = fastly_ai_runtime_control_virtual_key.foo.id

  target {
    provider_connection_id = "tfnonexistentconnection"
  }
}`, name),
				ExpectError: regexp.MustCompile(`failover targets not found`),
			},
		},
	})
}

// testAccCheckAIRuntimeControlFailoverPolicyRemote reads the policy for the
// test's virtual key from the API. targets lists provider connection resource
// names in the expected order; nil expects no targets.
func testAccCheckAIRuntimeControlFailoverPolicyRemote(targets []string, wantTimeout, want429, want5xx bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		keyResourceName := "fastly_ai_runtime_control_virtual_key.foo"
		rs, ok := s.RootModule().Resources[keyResourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", keyResourceName)
		}

		wantTargets := make([]string, len(targets))
		for i, name := range targets {
			tr, ok := s.RootModule().Resources[name]
			if !ok {
				return fmt.Errorf("resource not found: %s", name)
			}
			wantTargets[i] = tr.Primary.ID
		}

		conn := testAccProvider.Meta().(*APIClient).conn

		got, err := key.GetFailoverPolicy(context.TODO(), conn, &key.GetFailoverPolicyInput{
			KeyID: new(rs.Primary.ID),
		})
		if err != nil {
			return fmt.Errorf("error fetching failover policy for virtual key (%s): %s", rs.Primary.ID, err)
		}

		gotTargets := make([]string, len(got.Targets))
		for i, t := range got.Targets {
			gotTargets[i] = t.ProviderConnectionID
		}
		if fmt.Sprint(gotTargets) != fmt.Sprint(wantTargets) {
			return fmt.Errorf("bad targets, expected %v, got %v", wantTargets, gotTargets)
		}
		if got.TimeoutEnabled != wantTimeout {
			return fmt.Errorf("bad timeout_enabled, expected %t, got %t", wantTimeout, got.TimeoutEnabled)
		}
		if got.RateLimit429Enabled != want429 {
			return fmt.Errorf("bad rate_limit_429_enabled, expected %t, got %t", want429, got.RateLimit429Enabled)
		}
		if got.ServerError5xxEnabled != want5xx {
			return fmt.Errorf("bad server_error_5xx_enabled, expected %t, got %t", want5xx, got.ServerError5xxEnabled)
		}

		return nil
	}
}

// testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig creates two provider
// connections and a virtual key, followed by policy, which may be empty.
func testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig(name, policy string) string {
	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_provider_connection" "primary" {
  name     = "%[1]s-primary"
  base_url = "https://api.anthropic.com"
  api_key  = "tf-test-secret-key"
  models   = ["claude-sonnet-4-20250514"]
}

resource "fastly_ai_runtime_control_provider_connection" "fallback" {
  name     = "%[1]s-fallback"
  base_url = "https://api.anthropic.com"
  api_key  = "tf-test-secret-key"
  models   = ["claude-sonnet-4-20250514"]
}

resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name          = "%[1]s"
  provider_name = "Anthropic"
}
%[2]s`, name, policy)
}

// testAccAIRuntimeControlVirtualKeyFailoverPolicyPrimaryOnlyConfig is the same
// as testAccAIRuntimeControlVirtualKeyFailoverPolicyConfig without the fallback
// connection.
func testAccAIRuntimeControlVirtualKeyFailoverPolicyPrimaryOnlyConfig(name, policy string) string {
	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_provider_connection" "primary" {
  name     = "%[1]s-primary"
  base_url = "https://api.anthropic.com"
  api_key  = "tf-test-secret-key"
  models   = ["claude-sonnet-4-20250514"]
}

resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name          = "%[1]s"
  provider_name = "Anthropic"
}
%[2]s`, name, policy)
}
