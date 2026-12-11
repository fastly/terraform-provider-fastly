package fastly

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/key"
)

func TestAccFastlyAIRuntimeControlVirtualKey_basic(t *testing.T) {
	keyName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	updatedName := fmt.Sprintf("%s-updated", keyName)
	expiresAt := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second).Format(time.RFC3339)
	var keyID string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlVirtualKeyDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAIRuntimeControlVirtualKeyConfig(keyName, "Anthropic", expiresAt),
				Check: resource.ComposeTestCheckFunc(
					testAccCaptureResourceID("fastly_ai_runtime_control_virtual_key.foo", &keyID),
					testAccCheckAIRuntimeControlVirtualKeyRemoteState("fastly_ai_runtime_control_virtual_key.foo", keyName),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "name", keyName),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "provider_name", "Anthropic"),
					resource.TestCheckResourceAttrSet("fastly_ai_runtime_control_virtual_key.foo", "created_at"),
					resource.TestCheckResourceAttrSet("fastly_ai_runtime_control_virtual_key.foo", "access_token"),
					// None of these are set in config, so they must reflect
					// the API defaults without causing a diff.
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "security_enabled", "false"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "security_action", "log"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "spend_limit_enabled", "false"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "rpm_limit", "0"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "tpm_limit", "0"),
				),
			},
			{
				// The provider can be changed without replacing the key.
				Config: testAccAIRuntimeControlVirtualKeyConfig(updatedName, "OpenAI", expiresAt),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceIDUnchanged("fastly_ai_runtime_control_virtual_key.foo", &keyID),
					testAccCheckAIRuntimeControlVirtualKeyRemoteState("fastly_ai_runtime_control_virtual_key.foo", updatedName),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "name", updatedName),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "provider_name", "OpenAI"),
				),
			},
			{
				// The API cannot clear an expiration, so removing it must
				// replace the key.
				Config: testAccAIRuntimeControlVirtualKeyConfig(updatedName, "OpenAI", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceIDChanged("fastly_ai_runtime_control_virtual_key.foo", &keyID),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_virtual_key.foo", "expires_at", ""),
					resource.TestCheckResourceAttrSet("fastly_ai_runtime_control_virtual_key.foo", "access_token"),
				),
			},
			{
				ResourceName:      "fastly_ai_runtime_control_virtual_key.foo",
				ImportState:       true,
				ImportStateVerify: true,
				// The API only returns the access token on create; it cannot
				// be recovered via import.
				ImportStateVerifyIgnore: []string{"access_token"},
			},
		},
	})
}

func testAccCheckAIRuntimeControlVirtualKeyRemoteState(resourceName, expectedName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		conn := testAccProvider.Meta().(*APIClient).conn

		got, err := key.Get(context.TODO(), conn, &key.GetInput{
			KeyID: new(rs.Primary.ID),
		})
		if err != nil {
			return fmt.Errorf("error fetching AI Runtime Control virtual key (%s): %s", rs.Primary.ID, err)
		}

		if got.Name != expectedName {
			return fmt.Errorf("bad name, expected (%s), got (%s)", expectedName, got.Name)
		}

		return nil
	}
}

func testAccCheckAIRuntimeControlVirtualKeyDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fastly_ai_runtime_control_virtual_key" {
			continue
		}

		conn := testAccProvider.Meta().(*APIClient).conn
		got, err := key.Get(context.TODO(), conn, &key.GetInput{
			KeyID: new(rs.Primary.ID),
		})
		if err != nil {
			continue
		}
		// Virtual keys are soft deleted, so a deleted key may still be
		// returned rather than 404ing.
		if got.DeletedAt == nil {
			return fmt.Errorf("tried deleting AI Runtime Control virtual key (%s), but was still found", rs.Primary.ID)
		}
	}

	return nil
}

func testAccAIRuntimeControlVirtualKeyConfig(name, provider, expiresAt string) string {
	var expires string
	if expiresAt != "" {
		expires = fmt.Sprintf("\n  expires_at    = %q", expiresAt)
	}
	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name          = "%s"
  provider_name = "%s"%s
}`, name, provider, expires)
}

func testAccCaptureResourceID(resourceName string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		*id = rs.Primary.ID
		return nil
	}
}

func testAccCheckResourceIDUnchanged(resourceName string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID != *previous {
			return fmt.Errorf("expected %s to be updated in place, but ID changed from %s to %s", resourceName, *previous, rs.Primary.ID)
		}
		return nil
	}
}

func testAccCheckResourceIDChanged(resourceName string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("expected %s to be replaced, but ID is unchanged (%s)", resourceName, rs.Primary.ID)
		}
		return nil
	}
}

func TestAccFastlyAIRuntimeControlVirtualKey_firewallAndLimits(t *testing.T) {
	keyName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	resourceName := "fastly_ai_runtime_control_virtual_key.foo"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlVirtualKeyDestroy,
		Steps: []resource.TestStep{
			{
				// spend_limit_enabled is not accepted on create, so this also
				// exercises the follow-up update.
				Config: fmt.Sprintf(`
resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name                = "%s"
  provider_name       = "Anthropic"
  security_enabled    = true
  security_action     = "block"
  rpm_limit           = 60
  tpm_limit           = 100000
  spend_limit_enabled = true
}`, keyName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "security_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "security_action", "block"),
					resource.TestCheckResourceAttr(resourceName, "rpm_limit", "60"),
					resource.TestCheckResourceAttr(resourceName, "tpm_limit", "100000"),
					resource.TestCheckResourceAttr(resourceName, "spend_limit_enabled", "true"),
					resource.TestCheckResourceAttrSet(resourceName, "spend_limit_enabled_on"),
				),
			},
			{
				// Removing the limits must clear them rather than leave the
				// previous values in place.
				Config: fmt.Sprintf(`
resource "fastly_ai_runtime_control_virtual_key" "foo" {
  name             = "%s"
  provider_name    = "Anthropic"
  security_enabled = false
  security_action  = "log"
}`, keyName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAIRuntimeControlVirtualKeyLimits(resourceName, nil, nil),
					resource.TestCheckResourceAttr(resourceName, "security_enabled", "false"),
					resource.TestCheckResourceAttr(resourceName, "security_action", "log"),
					resource.TestCheckResourceAttr(resourceName, "rpm_limit", "0"),
					resource.TestCheckResourceAttr(resourceName, "tpm_limit", "0"),
					resource.TestCheckResourceAttr(resourceName, "spend_limit_enabled", "false"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"access_token"},
			},
		},
	})
}

func testAccCheckAIRuntimeControlVirtualKeyLimits(resourceName string, wantRPM, wantTPM *int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		conn := testAccProvider.Meta().(*APIClient).conn

		got, err := key.Get(context.TODO(), conn, &key.GetInput{
			KeyID: new(rs.Primary.ID),
		})
		if err != nil {
			return fmt.Errorf("error fetching AI Runtime Control virtual key (%s): %s", rs.Primary.ID, err)
		}

		if !equalIntPtr(got.RPMLimit, wantRPM) {
			return fmt.Errorf("bad rpm_limit, expected (%v), got (%v)", wantRPM, got.RPMLimit)
		}
		if !equalIntPtr(got.TPMLimit, wantTPM) {
			return fmt.Errorf("bad tpm_limit, expected (%v), got (%v)", wantTPM, got.TPMLimit)
		}

		return nil
	}
}

func equalIntPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
