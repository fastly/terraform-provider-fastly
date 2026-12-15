package fastly

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	"github.com/fastly/go-fastly/v19/fastly/airuntimecontrol/v1/providerconnection"
)

func TestAccFastlyAIRuntimeControlProviderConnection_basic(t *testing.T) {
	name := fmt.Sprintf("tf-test-%s", acctest.RandString(10))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlProviderConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAIRuntimeControlProviderConnectionConfig(name, "https://api.openai.com", []string{"gpt-4o"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAIRuntimeControlProviderConnectionRemoteState("fastly_ai_runtime_control_provider_connection.foo", name, []string{"gpt-4o"}),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_provider_connection.foo", "name", name),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_provider_connection.foo", "models.#", "1"),
					resource.TestCheckResourceAttrSet("fastly_ai_runtime_control_provider_connection.foo", "created_at"),
					resource.TestCheckResourceAttrSet("fastly_ai_runtime_control_provider_connection.foo", "secret_id"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_provider_connection.foo", "auth_type", "api-key"),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_provider_connection.foo", "region", ""),
				),
			},
			{
				Config: testAccAIRuntimeControlProviderConnectionConfig(name, "https://api.openai.com", []string{"gpt-4o", "gpt-4o-mini"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAIRuntimeControlProviderConnectionRemoteState("fastly_ai_runtime_control_provider_connection.foo", name, []string{"gpt-4o", "gpt-4o-mini"}),
					resource.TestCheckResourceAttr("fastly_ai_runtime_control_provider_connection.foo", "models.#", "2"),
				),
			},
			{
				ResourceName:      "fastly_ai_runtime_control_provider_connection.foo",
				ImportState:       true,
				ImportStateVerify: true,
				// The API doesn't return the provider's secret key.
				ImportStateVerifyIgnore: []string{"api_key"},
			},
		},
	})
}

func testAccCheckAIRuntimeControlProviderConnectionRemoteState(resourceName, expectedName string, expectedModels []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		conn := testAccProvider.Meta().(*APIClient).conn

		got, err := providerconnection.Get(context.TODO(), conn, &providerconnection.GetInput{
			ID: new(rs.Primary.ID),
		})
		if err != nil {
			return fmt.Errorf("error fetching AI Runtime Control provider connection (%s): %s", rs.Primary.ID, err)
		}

		if got.Name != expectedName {
			return fmt.Errorf("bad name, expected (%s), got (%s)", expectedName, got.Name)
		}
		if len(got.Models) != len(expectedModels) {
			return fmt.Errorf("bad models, expected (%v), got (%v)", expectedModels, got.Models)
		}

		for _, want := range expectedModels {
			var found bool
			for _, have := range got.Models {
				if want == have {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("bad models, expected (%v) to contain (%s)", got.Models, want)
			}
		}

		return nil
	}
}

func testAccCheckAIRuntimeControlProviderConnectionDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "fastly_ai_runtime_control_provider_connection" {
			continue
		}

		conn := testAccProvider.Meta().(*APIClient).conn
		_, err := providerconnection.Get(context.TODO(), conn, &providerconnection.GetInput{
			ID: new(rs.Primary.ID),
		})
		if err == nil {
			return fmt.Errorf("tried deleting AI Runtime Control provider connection (%s), but was still found", rs.Primary.ID)
		}
	}

	return nil
}

func testAccAIRuntimeControlProviderConnectionConfig(name, baseURL string, models []string) string {
	quoted := make([]string, len(models))
	for i, m := range models {
		quoted[i] = fmt.Sprintf("%q", m)
	}

	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name     = "%s"
  base_url = "%s"
  api_key  = "tf-test-secret-key"
  models   = [%s]
}`, name, baseURL, strings.Join(quoted, ", "))
}

func TestAccFastlyAIRuntimeControlProviderConnection_awsIAM(t *testing.T) {
	resourceName := "fastly_ai_runtime_control_provider_connection.foo"
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlProviderConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAIRuntimeControlProviderConnectionAWSIAMConfig("us-east-1", "arn:aws:iam::123456789012:role/FastlyBedrockAccess"),
				Check: resource.ComposeTestCheckFunc(
					testAccCaptureResourceID(resourceName, &id),
					testAccCheckAIRuntimeControlProviderConnectionRemoteAuth("aws-iam", "us-east-1"),
					resource.TestCheckResourceAttr(resourceName, "name", "bedrock"),
					resource.TestCheckResourceAttr(resourceName, "auth_type", "aws-iam"),
					resource.TestCheckResourceAttr(resourceName, "region", "us-east-1"),
					resource.TestCheckResourceAttr(resourceName, "base_url", ""),
				),
			},
			{
				// Credentials and region update in place.
				Config: testAccAIRuntimeControlProviderConnectionAWSIAMConfig("us-west-2", "arn:aws:iam::123456789012:role/FastlyBedrockAccessUpdated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceIDUnchanged(resourceName, &id),
					testAccCheckAIRuntimeControlProviderConnectionRemoteAuth("aws-iam", "us-west-2"),
					resource.TestCheckResourceAttr(resourceName, "customer_role_arn", "arn:aws:iam::123456789012:role/FastlyBedrockAccessUpdated"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The API doesn't return credentials.
				ImportStateVerifyIgnore: []string{"customer_role_arn"},
			},
		},
	})
}

func TestAccFastlyAIRuntimeControlProviderConnection_gcpIAM(t *testing.T) {
	resourceName := "fastly_ai_runtime_control_provider_connection.foo"
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlProviderConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccAIRuntimeControlProviderConnectionGCPIAMConfig("us-central1", "fastly-pool"),
				Check: resource.ComposeTestCheckFunc(
					testAccCaptureResourceID(resourceName, &id),
					testAccCheckAIRuntimeControlProviderConnectionRemoteAuth("gcp-iam", "us-central1"),
					resource.TestCheckResourceAttr(resourceName, "name", "vertex"),
					resource.TestCheckResourceAttr(resourceName, "auth_type", "gcp-iam"),
					resource.TestCheckResourceAttr(resourceName, "region", "us-central1"),
					resource.TestCheckResourceAttr(resourceName, "base_url", ""),
				),
			},
			{
				Config: testAccAIRuntimeControlProviderConnectionGCPIAMConfig("europe-west4", "fastly-pool-updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckResourceIDUnchanged(resourceName, &id),
					testAccCheckAIRuntimeControlProviderConnectionRemoteAuth("gcp-iam", "europe-west4"),
					resource.TestCheckResourceAttr(resourceName, "pool_id", "fastly-pool-updated"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// The API doesn't return credentials.
				ImportStateVerifyIgnore: []string{"pool_id", "workload_provider_id", "service_account_email", "project_id", "project_number"},
			},
		},
	})
}

// Invalid combinations are rejected at plan time, before any API request.
func TestAccFastlyAIRuntimeControlProviderConnection_invalidAuth(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckAIRuntimeControlProviderConnectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: `
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name     = "openai"
  base_url = "https://api.openai.com"
  models   = ["gpt-4o"]
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`api_key` is required when `auth_type` is \"api-key\""),
			},
			{
				Config: `
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name              = "bedrock"
  auth_type         = "aws-iam"
  customer_role_arn = "arn:aws:iam::123456789012:role/FastlyBedrockAccess"
  base_url          = "https://api.openai.com"
  models            = ["anthropic.claude-sonnet-4-20250514-v1:0"]
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`region` is required when `auth_type` is \"aws-iam\""),
			},
			{
				Config: `
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name              = "my-bedrock"
  auth_type         = "aws-iam"
  region            = "us-east-1"
  customer_role_arn = "arn:aws:iam::123456789012:role/FastlyBedrockAccess"
  models            = ["anthropic.claude-sonnet-4-20250514-v1:0"]
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("`name` must be \"bedrock\" when `auth_type` is \"aws-iam\""),
			},
		},
	})
}

// testAccCheckAIRuntimeControlProviderConnectionRemoteAuth reads the test's
// provider connection from the API.
func testAccCheckAIRuntimeControlProviderConnectionRemoteAuth(wantAuthType, wantRegion string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceName := "fastly_ai_runtime_control_provider_connection.foo"
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		conn := testAccProvider.Meta().(*APIClient).conn

		got, err := providerconnection.Get(context.TODO(), conn, &providerconnection.GetInput{
			ID: new(rs.Primary.ID),
		})
		if err != nil {
			return fmt.Errorf("error fetching AI Runtime Control provider connection (%s): %s", rs.Primary.ID, err)
		}

		if got.AuthType != wantAuthType {
			return fmt.Errorf("bad auth_type, expected (%s), got (%s)", wantAuthType, got.AuthType)
		}
		if got.Region != wantRegion {
			return fmt.Errorf("bad region, expected (%s), got (%s)", wantRegion, got.Region)
		}

		return nil
	}
}

func testAccAIRuntimeControlProviderConnectionAWSIAMConfig(region, roleARN string) string {
	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name              = "bedrock"
  auth_type         = "aws-iam"
  region            = "%s"
  customer_role_arn = "%s"
  models            = ["anthropic.claude-sonnet-4-20250514-v1:0"]
}`, region, roleARN)
}

func testAccAIRuntimeControlProviderConnectionGCPIAMConfig(region, poolID string) string {
	return fmt.Sprintf(`
resource "fastly_ai_runtime_control_provider_connection" "foo" {
  name                  = "vertex"
  auth_type             = "gcp-iam"
  region                = "%s"
  pool_id               = "%s"
  workload_provider_id  = "fastly-provider"
  service_account_email = "arc@tf-test-project.iam.gserviceaccount.com"
  project_id            = "tf-test-project"
  project_number        = "123456789012"
  models                = ["claude-sonnet-4@20250514"]
}`, region, poolID)
}
