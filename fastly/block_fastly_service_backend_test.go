package fastly

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	gofastly "github.com/fastly/go-fastly/v19/fastly"
)

func TestResourceFastlyFlattenBackend(t *testing.T) {
	cases := []struct {
		serviceMetadata ServiceMetadata
		remote          []*gofastly.Backend
		local           []map[string]any
	}{
		{
			serviceMetadata: ServiceMetadata{
				serviceType: ServiceTypeVCL,
			},
			remote: []*gofastly.Backend{
				{
					Name:                new("test.notexample.com"),
					Address:             new("www.notexample.com"),
					OverrideHost:        new("origin.example.com"),
					Port:                new(80),
					AutoLoadbalance:     new(false),
					BetweenBytesTimeout: new(10000),
					ConnectTimeout:      new(1000),
					ErrorThreshold:      new(0),
					FirstByteTimeout:    new(15000),
					KeepAliveTime:       new(1500),
					MaxConn:             new(200),
					MaxLifetime:         new(30000),
					MaxUse:              new(10),
					RequestCondition:    new(""),
					HealthCheck:         new(""),
					UseSSL:              new(false),
					ShareKey:            new("sharedkey"),
					SSLCheckCert:        new(true),
					SSLCACert:           new(""),
					SSLCertHostname:     new(""),
					SSLSNIHostname:      new(""),
					SSLClientKey:        new(""),
					SSLClientCert:       new(""),
					MaxTLSVersion:       new(""),
					MinTLSVersion:       new(""),
					SSLCiphers:          new("foo:bar:baz"),
					SSLEnablePQKEX:      new(true),
					Shield:              new("lga-ny-us"),
					Weight:              new(100),
				},
			},
			local: []map[string]any{
				{
					"name":                  "test.notexample.com",
					"address":               "www.notexample.com",
					"override_host":         "origin.example.com",
					"port":                  80,
					"auto_loadbalance":      false,
					"between_bytes_timeout": 10000,
					"connect_timeout":       1000,
					"error_threshold":       0,
					"first_byte_timeout":    15000,
					"keepalive_time":        1500,
					"max_conn":              200,
					"max_lifetime":          30000,
					"max_use":               10,
					"request_condition":     "",
					"healthcheck":           "",
					"use_ssl":               false,
					"ssl_check_cert":        true,
					"ssl_ca_cert":           "",
					"ssl_cert_hostname":     "",
					"ssl_sni_hostname":      "",
					"ssl_client_key":        "",
					"ssl_client_cert":       "",
					"max_tls_version":       "",
					"min_tls_version":       "",
					"ssl_ciphers":           "foo:bar:baz",
					"ssl_enable_pq_kex":     "true",
					"share_key":             "sharedkey",
					"shield":                "lga-ny-us",
					"weight":                100,
				},
			},
		},
		{
			serviceMetadata: ServiceMetadata{
				serviceType: ServiceTypeVCL,
			},
			remote: []*gofastly.Backend{
				{
					Name:                new("test.notexample.com"),
					Address:             new("www.notexample.com"),
					OverrideHost:        new(""),
					Port:                new(80),
					AutoLoadbalance:     new(false),
					BetweenBytesTimeout: new(10000),
					ConnectTimeout:      new(1000),
					ErrorThreshold:      new(0),
					FirstByteTimeout:    new(15000),
					KeepAliveTime:       new(0),
					MaxConn:             new(200),
					RequestCondition:    new(""),
					HealthCheck:         new(""),
					UseSSL:              new(false),
					ShareKey:            new(""),
					SSLCheckCert:        new(true),
					SSLCACert:           new(""),
					SSLCertHostname:     new(""),
					SSLSNIHostname:      new(""),
					SSLClientKey:        new(""),
					SSLClientCert:       new(""),
					MaxTLSVersion:       new(""),
					MinTLSVersion:       new(""),
					SSLCiphers:          new(""),
					Shield:              new(""),
					Weight:              new(100),
					IAMVendor:           new("aws"),
					IAMRegion:           new("us-east-1"),
					IAMProduct:          new("aws-s3"),
					IAMRole:             new("tester"),
					IAMExternalID:       new("aws-external-id"),
				},
			},
			local: []map[string]any{
				{
					"name":                  "test.notexample.com",
					"address":               "www.notexample.com",
					"override_host":         "",
					"port":                  80,
					"auto_loadbalance":      false,
					"between_bytes_timeout": 10000,
					"connect_timeout":       1000,
					"error_threshold":       0,
					"first_byte_timeout":    15000,
					"keepalive_time":        0,
					"max_conn":              200,
					"request_condition":     "",
					"healthcheck":           "",
					"use_ssl":               false,
					"ssl_check_cert":        true,
					"ssl_ca_cert":           "",
					"ssl_cert_hostname":     "",
					"ssl_sni_hostname":      "",
					"ssl_client_key":        "",
					"ssl_client_cert":       "",
					"max_tls_version":       "",
					"min_tls_version":       "",
					"ssl_ciphers":           "",
					"share_key":             "",
					"shield":                "",
					"weight":                100,
					"iam_vendor":            "aws",
					"iam_region":            "us-east-1",
					"iam_product":           "aws-s3",
					"iam_role":              "tester",
					"iam_external_id":       "aws-external-id",
					"ssl_enable_pq_kex":     "default",
				},
			},
		},
	}

	for _, c := range cases {
		out := flattenBackend(c.remote, c.serviceMetadata)
		if !reflect.DeepEqual(out, c.local) {
			t.Fatalf("Error matching:\nexpected: %#v\n     got: %#v", c.local, out)
		}
	}
}

func TestResourceFastlyFlattenBackendCompute(t *testing.T) {
	cases := []struct {
		serviceMetadata ServiceMetadata
		remote          []*gofastly.Backend
		local           []map[string]any
	}{
		{
			serviceMetadata: ServiceMetadata{
				serviceType: ServiceTypeCompute,
			},
			remote: []*gofastly.Backend{
				{
					Name:                new("test.notexample.com"),
					Address:             new("www.notexample.com"),
					OverrideHost:        new("origin.example.com"),
					Port:                new(80),
					BetweenBytesTimeout: new(10000),
					ConnectTimeout:      new(1000),
					ErrorThreshold:      new(0),
					FirstByteTimeout:    new(15000),
					KeepAliveTime:       new(1500),
					MaxConn:             new(200),
					MaxLifetime:         new(30000),
					MaxUse:              new(10),
					HealthCheck:         new(""),
					UseSSL:              new(false),
					SSLCheckCert:        new(true),
					SSLCACert:           new(""),
					SSLCertHostname:     new(""),
					SSLSNIHostname:      new(""),
					SSLClientKey:        new(""),
					SSLClientCert:       new(""),
					MaxTLSVersion:       new(""),
					MinTLSVersion:       new(""),
					SSLCiphers:          new("foo:bar:baz"),
					Shield:              new("lga-ny-us"),
					Weight:              new(100),
				},
			},
			local: []map[string]any{
				{
					"name":                  "test.notexample.com",
					"address":               "www.notexample.com",
					"override_host":         "origin.example.com",
					"port":                  80,
					"between_bytes_timeout": 10000,
					"connect_timeout":       1000,
					"error_threshold":       0,
					"first_byte_timeout":    15000,
					"keepalive_time":        1500,
					"max_conn":              200,
					"max_lifetime":          30000,
					"max_use":               10,
					"healthcheck":           "",
					"use_ssl":               false,
					"ssl_check_cert":        true,
					"ssl_ca_cert":           "",
					"ssl_cert_hostname":     "",
					"ssl_sni_hostname":      "",
					"ssl_client_key":        "",
					"ssl_client_cert":       "",
					"max_tls_version":       "",
					"min_tls_version":       "",
					"ssl_ciphers":           "foo:bar:baz",
					"shield":                "lga-ny-us",
					"weight":                100,
				},
			},
		},
		{
			serviceMetadata: ServiceMetadata{
				serviceType: ServiceTypeCompute,
			},
			remote: []*gofastly.Backend{
				{
					Name:                new("test.notexample.com"),
					Address:             new("www.notexample.com"),
					OverrideHost:        new(""),
					Port:                new(80),
					BetweenBytesTimeout: new(10000),
					ConnectTimeout:      new(1000),
					ErrorThreshold:      new(0),
					FirstByteTimeout:    new(15000),
					KeepAliveTime:       new(0),
					MaxConn:             new(200),
					HealthCheck:         new(""),
					UseSSL:              new(false),
					SSLCheckCert:        new(true),
					SSLCACert:           new(""),
					SSLCertHostname:     new(""),
					SSLSNIHostname:      new(""),
					SSLClientKey:        new(""),
					SSLClientCert:       new(""),
					MaxTLSVersion:       new(""),
					MinTLSVersion:       new(""),
					SSLCiphers:          new(""),
					Shield:              new(""),
					Weight:              new(100),
				},
			},
			local: []map[string]any{
				{
					"name":                  "test.notexample.com",
					"address":               "www.notexample.com",
					"override_host":         "",
					"port":                  80,
					"between_bytes_timeout": 10000,
					"connect_timeout":       1000,
					"error_threshold":       0,
					"first_byte_timeout":    15000,
					"keepalive_time":        0,
					"max_conn":              200,
					"healthcheck":           "",
					"use_ssl":               false,
					"ssl_check_cert":        true,
					"ssl_ca_cert":           "",
					"ssl_cert_hostname":     "",
					"ssl_sni_hostname":      "",
					"ssl_client_key":        "",
					"ssl_client_cert":       "",
					"max_tls_version":       "",
					"min_tls_version":       "",
					"ssl_ciphers":           "",
					"shield":                "",
					"weight":                100,
				},
			},
		},
	}

	for _, c := range cases {
		out := flattenBackend(c.remote, c.serviceMetadata)
		if !reflect.DeepEqual(out, c.local) {
			t.Fatalf("Error matching:\nexpected: %#v\n     got: %#v", c.local, out)
		}
	}
}

func TestAccFastlyServiceVCLBackend_basic(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))
	backendName := fmt.Sprintf("backend-tf-%s", acctest.RandString(10))
	backendAddress := "httpbin.org"

	// The following backends are what we expect to exist after all our Terraform
	// configuration settings have been applied. We expect them to correlate to
	// the specific backend definitions in the Terraform configuration.

	b1 := gofastly.Backend{
		Address:  new(backendAddress),
		Name:     new(backendName),
		Port:     new(443),
		ShareKey: new("sharedkey"),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}
	// This validates the ShareKey is unset and max_lifetime/max_use are updated.
	b1Updated := gofastly.Backend{
		Address:     new(backendAddress),
		Name:        new(backendName),
		Port:        new(443),
		MaxLifetime: new(60000),
		MaxUse:      new(20),
		// Validates ssl_enable_pq_kex can be enabled on update.
		SSLEnablePQKEX: new(true),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}
	// This validates that max_lifetime/max_use can be reset to 0 (unlimited)
	// and that ssl_enable_pq_kex can be updated to "default" (null).
	b1Reset := gofastly.Backend{
		SSLEnablePQKEX: nil,
		Address:        new(backendAddress),
		Name:           new(backendName),
		Port:           new(443),
		// The null reset makes this a JSON update, where 0 is stored as 0
		// rather than null.
		MaxLifetime: new(0),
		MaxUse:      new(0),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}
	b2 := gofastly.Backend{
		Address: new(backendAddress),
		Name:    new(backendName + " new"),
		Port:    new(443),
		// Validates ssl_enable_pq_kex can be explicitly disabled on create.
		SSLEnablePQKEX: new(false),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil, // JSON create sends "" as null
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil, // JSON create sends "" as null
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}
	// Validates ssl_enable_pq_kex can be explicitly set to "default" (null) on create.
	b3 := gofastly.Backend{
		SSLEnablePQKEX: nil,
		Address:        new(backendAddress),
		Name:           new(backendName + " new with use ssl"),
		// NOTE: We don't set the port attribute in the Terraform configuration, and
		// so the Terraform provider defaults to setting that to port 80. This test
		// validates that the Fastly API currently accepts port 80 (although the
		// setting of use_ssl would otherwise cause you to expect some kind of API
		// validation to prevent port 80 from being used).
		Port:            new(80),
		SSLCertHostname: new("httpbin.org"),
		UseSSL:          new(true),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
	}
	b4 := gofastly.Backend{
		Address:    new(backendAddress),
		Name:       new(backendName + " ipv6"),
		Port:       new(443),
		PreferIPv6: new(true),
		// Validates ssl_enable_pq_kex can be enabled on create.
		SSLEnablePQKEX: new(true),

		// NOTE: The following are defaults applied by the API.
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil, // JSON create sends "" as null
		Hostname:            new(backendAddress),
		MaxConn:             new(200),
		RequestCondition:    new(""),
		Shield:              nil, // JSON create sends "" as null
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceVCLBackend(serviceName, domainName, backendAddress, backendName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "name", serviceName),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					testAccCheckFastlyServiceVCLBackendAttributes(&service, []*gofastly.Backend{&b1}),
				),
			},

			{
				Config: testAccServiceVCLBackendUpdate(serviceName, domainName, backendAddress, backendName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "4"),
					testAccCheckFastlyServiceVCLBackendAttributes(&service, []*gofastly.Backend{&b1Updated, &b2, &b3, &b4}),
				),
			},

			{
				Config: testAccServiceVCLBackendReset(serviceName, domainName, backendAddress, backendName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					testAccCheckFastlyServiceVCLBackendAttributes(&service, []*gofastly.Backend{&b1Reset}),
				),
			},
		},
	})
}

// NOTE: We set the port to 443 so we can validate the API is expecting SSL/TLS
// related attributes to not be accidentally sent with empty strings.
func testAccServiceVCLBackend(serviceName, domainName, backendAddress, backendName string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address   = "%s"
    name      = "%s"
    port      = 443
    share_key = "sharedkey"
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName)
}

// NOTE: We set the port to 443 so we can validate the API is expecting SSL/TLS
// related attributes to not be accidentally sent with empty strings.
func testAccServiceVCLBackendUpdate(serviceName, domainName, backendAddress, backendName string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address           = "%s"
    name              = "%s"
    port              = 443
    max_lifetime      = 60000
    max_use           = 20
    ssl_enable_pq_kex = true
  }

  backend {
    address           = "%s"
    name              = "%s new"
    port              = 443
    ssl_enable_pq_kex = false
  }

  backend {
    address           = "%s"
    name              = "%s new with use ssl"
    use_ssl           = true
    ssl_cert_hostname = "httpbin.org"
    ssl_enable_pq_kex = "default"
  }

  backend {
    address           = "%s"
    name              = "%s ipv6"
    port              = 443
    prefer_ipv6       = true
    ssl_enable_pq_kex = true
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName, backendAddress, backendName, backendAddress, backendName, backendAddress, backendName)
}

func testAccServiceVCLBackendReset(serviceName, domainName, backendAddress, backendName string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address           = "%s"
    name              = "%s"
    port              = 443
    max_lifetime      = 0
    max_use           = 0
    ssl_enable_pq_kex = "default"
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName)
}

func TestAccFastlyServiceVCLBackend_BooleanFieldsPreservedOnTimeoutUpdate(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := acctest.RandomWithPrefix("tf-backend")
	domainName := fmt.Sprintf("test.%s.com", acctest.RandString(10))
	backendAddress := "httpbin.org"
	backendName := "test-backend"

	// Values we want to preserve
	useSSL := true
	sslCheckCert := false
	preferIPv6 := true
	autoLoadbalance := true

	initialConnectTimeout := 1000
	updatedConnectTimeout := 2000

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,

		Steps: []resource.TestStep{
			// Step 1: Create
			{
				Config: testAccServiceVCLBackendWithBooleansAndConnectTimeout(
					serviceName, domainName, backendAddress, backendName,
					useSSL, sslCheckCert, preferIPv6, autoLoadbalance, initialConnectTimeout,
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.use_ssl", fmt.Sprintf("%t", useSSL)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.ssl_check_cert", fmt.Sprintf("%t", sslCheckCert)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.prefer_ipv6", fmt.Sprintf("%t", preferIPv6)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.auto_loadbalance", fmt.Sprintf("%t", autoLoadbalance)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.connect_timeout", fmt.Sprintf("%d", initialConnectTimeout)),
				),
			},
			// Step 2: Update connect_timeout only
			{
				Config: testAccServiceVCLBackendWithBooleansAndConnectTimeout(
					serviceName, domainName, backendAddress, backendName,
					useSSL, sslCheckCert, preferIPv6, autoLoadbalance, updatedConnectTimeout,
				),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.use_ssl", fmt.Sprintf("%t", useSSL)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.ssl_check_cert", fmt.Sprintf("%t", sslCheckCert)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.prefer_ipv6", fmt.Sprintf("%t", preferIPv6)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.auto_loadbalance", fmt.Sprintf("%t", autoLoadbalance)),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.connect_timeout", fmt.Sprintf("%d", updatedConnectTimeout)),
				),
			},
		},
	})
}

func testAccServiceVCLBackendWithBooleansAndConnectTimeout(
	serviceName, domainName, backendAddress, backendName string,
	useSSL, sslCheckCert, preferIPv6, autoLoadbalance bool,
	connectTimeout int,
) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name = "%s"
  }

  backend {
    address            = "%s"
    name               = "%s"
    use_ssl            = %t
    ssl_check_cert     = %t
    prefer_ipv6        = %t
    auto_loadbalance   = %t
    connect_timeout    = %d
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName,
		useSSL, sslCheckCert, preferIPv6, autoLoadbalance, connectTimeout)
}

func TestAccFastlyServiceVCLBackend_Minimal(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))
	backendName := fmt.Sprintf("backend-tf-%s", acctest.RandString(10))
	backendAddress := "httpbin.org"

	// Expected backend with minimal configuration and API defaults
	backend := gofastly.Backend{
		Address: new(backendAddress),
		Name:    new(backendName),
		Port:    new(443),

		// NOTE: The following are defaults applied by the API
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		KeepAliveTime:       nil, // API returns null when not configured
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceVCLBackendMinimal(serviceName, domainName, backendAddress, backendName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "name", serviceName),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					testAccCheckFastlyServiceVCLBackendAttributes(&service, []*gofastly.Backend{&backend}),
				),
			},
		},
	})
}

func testAccServiceVCLBackendMinimal(serviceName, domainName, backendAddress, backendName string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address = "%s"
    name    = "%s"
    port    = 443
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName)
}

func TestAccFastlyServiceVCLBackend_IAM(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))
	backendName := fmt.Sprintf("backend-tf-%s", acctest.RandString(10))
	backendAddress := "httpbin.org"

	externalID := testAccCustomerID(t)

	// Expected backend with API defaults and IAM configuration
	backend := gofastly.Backend{
		Address: new(backendAddress),
		Name:    new(backendName),
		Port:    new(443),

		// NOTE: The following are defaults applied by the API
		AutoLoadbalance:     new(false),
		BetweenBytesTimeout: new(10000),
		Comment:             new(""),
		ConnectTimeout:      new(1000),
		ErrorThreshold:      new(0),
		FirstByteTimeout:    new(15000),
		HealthCheck:         nil,
		Hostname:            new(backendAddress),
		KeepAliveTime:       nil, // API returns null when not configured
		MaxConn:             new(200),
		PreferIPv6:          new(false),
		RequestCondition:    new(""),
		Shield:              nil,
		SSLCheckCert:        new(true),
		Weight:              new(100),
		UseSSL:              new(false),

		// IAM configuration
		IAMVendor:     new("aws"),
		IAMRegion:     new("us-east-1"),
		IAMProduct:    new("aws-s3"),
		IAMRole:       new("tester"),
		IAMExternalID: new(externalID),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceVCLBackendIAM(serviceName, domainName, backendAddress, backendName, externalID),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "name", serviceName),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
					testAccCheckFastlyServiceVCLBackendAttributes(&service, []*gofastly.Backend{&backend}),
				),
			},
		},
	})
}

func testAccServiceVCLBackendIAM(serviceName, domainName, backendAddress, backendName, externalID string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address         = "%s"
    name            = "%s"
    port            = 443
    iam_vendor      = "aws"
    iam_region      = "us-east-1"
    iam_product     = "aws-s3"
    iam_role        = "tester"
    iam_external_id = "%s"
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName, externalID)
}

func testAccCheckFastlyServiceVCLBackendAttributes(service *gofastly.ServiceDetail, want []*gofastly.Backend) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		conn := testAccProvider.Meta().(*APIClient).conn
		have, err := conn.ListBackends(context.TODO(), &gofastly.ListBackendsInput{
			ServiceID:      gofastly.ToValue(service.ServiceID),
			ServiceVersion: gofastly.ToValue(service.ActiveVersion.Number),
		})
		if err != nil {
			return fmt.Errorf("error looking up Backends for (%s), version (%v): %s", gofastly.ToValue(service.Name), gofastly.ToValue(service.ActiveVersion.Number), err)
		}

		if len(have) != len(want) {
			return fmt.Errorf("backend list count mismatch, expected (%d), got (%d)", len(want), len(have))
		}

		var found int
		for _, w := range want {
			for _, h := range have {
				if gofastly.ToValue(w.Name) == gofastly.ToValue(h.Name) {
					// we don't know these things ahead of time, so populate them now
					w.ServiceID = service.ServiceID
					w.ServiceVersion = service.ActiveVersion.Number
					// We don't track these, so clear them out because we also won't know
					// these ahead of time
					h.CreatedAt = nil
					h.UpdatedAt = nil
					if diff := cmp.Diff(w, h); diff != "" {
						return fmt.Errorf("bad match Backend match: %s", diff)
					}
					found++
				}
			}
		}

		if found != len(want) {
			return fmt.Errorf("error matching Backends (%d/%d)", found, len(want))
		}

		return nil
	}
}

func TestNullableBool(t *testing.T) {
	for _, v := range []string{"true", "false", "default"} {
		if got := flattenNullableBool(expandNullableBool(v)); got != v {
			t.Errorf("round trip of %q: got %q", v, got)
		}
	}
}

// testAccCustomerID returns the customer ID for FASTLY_API_KEY, for use as an
// iam_external_id (which must be a customer ID, service ID, or
// <customer_id>-<service_id>). It skips the test unless TF_ACC is set.
func testAccCustomerID(t *testing.T) string {
	t.Helper()
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skipf("acceptance tests skipped unless env '%s' set", resource.EnvTfAcc)
	}
	testAccPreCheck(t)
	conn, err := gofastly.NewClient(os.Getenv("FASTLY_API_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	user, err := conn.GetCurrentUser(context.TODO())
	if err != nil {
		t.Fatal(err)
	}
	return gofastly.ToValue(user.CustomerID)
}

// TestAccFastlyServiceVCLBackend_ClearStringFields validates that removing
// optional string attributes from a backend clears them on the API.
func TestAccFastlyServiceVCLBackend_ClearStringFields(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))
	backendName := fmt.Sprintf("backend-tf-%s", acctest.RandString(10))
	backendAddress := "httpbin.org"

	customerID := testAccCustomerID(t)
	key, cert, caCert, err := generateKeyAndCertWithCA(backendAddress)
	if err != nil {
		t.Fatal(err)
	}

	set := fmt.Sprintf(`
    override_host     = "origin.example.com"
    healthcheck       = "tf-healthcheck"
    shield            = "amsterdam-nl"
    request_condition = "tf-request-condition"
    share_key         = "sharedkey"
    ssl_ca_cert       = %q
    ssl_client_cert   = %q
    ssl_client_key    = %q
    ssl_cert_hostname = "httpbin.org"
    ssl_sni_hostname  = "httpbin.org"
    ssl_ciphers       = "ECDHE-RSA-AES128-GCM-SHA256"
    min_tls_version   = "1.2"
    max_tls_version   = "1.3"
    iam_vendor        = "aws"
    iam_region        = "us-east-1"
    iam_product       = "aws-s3"
    iam_role          = "tester"
    iam_external_id   = %q`, caCert, cert, key, customerID)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccServiceVCLBackendClearStringFields(serviceName, domainName, backendAddress, backendName, set),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.#", "1"),
				),
			},
			{
				Config: testAccServiceVCLBackendClearStringFields(serviceName, domainName, backendAddress, backendName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServiceExists("fastly_service_vcl.foo", &service),
					testAccCheckFastlyServiceVCLBackendStringFieldsCleared(&service, backendName),
				),
			},
		},
	})
}

func testAccServiceVCLBackendClearStringFields(serviceName, domainName, backendAddress, backendName, fields string) string {
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  condition {
    name      = "tf-request-condition"
    type      = "REQUEST"
    priority  = 10
    statement = "req.url ~ \"^/foo\""
  }

  healthcheck {
    name = "tf-healthcheck"
    host = "%s"
    path = "/status/200"
  }

  backend {
    address = "%s"
    name    = "%s"
    port           = 443
    use_ssl        = true
    ssl_check_cert = false # so the config stays valid once ssl_cert_hostname is cleared%s
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendAddress, backendName, fields)
}

// testAccCheckFastlyServiceVCLBackendStringFieldsCleared fails, listing each
// field, if any optional string field on the backend is still set.
func testAccCheckFastlyServiceVCLBackendStringFieldsCleared(service *gofastly.ServiceDetail, name string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		conn := testAccProvider.Meta().(*APIClient).conn
		b, err := conn.GetBackend(context.TODO(), &gofastly.GetBackendInput{
			ServiceID:      gofastly.ToValue(service.ServiceID),
			ServiceVersion: gofastly.ToValue(service.ActiveVersion.Number),
			Name:           name,
		})
		if err != nil {
			return fmt.Errorf("error looking up Backend (%s): %s", name, err)
		}

		fields := []struct {
			name  string
			value *string
		}{
			{"override_host", b.OverrideHost},
			{"healthcheck", b.HealthCheck},
			{"shield", b.Shield},
			{"request_condition", b.RequestCondition},
			{"share_key", b.ShareKey},
			{"ssl_ca_cert", b.SSLCACert},
			{"ssl_client_cert", b.SSLClientCert},
			{"ssl_client_key", b.SSLClientKey},
			{"ssl_cert_hostname", b.SSLCertHostname},
			{"ssl_sni_hostname", b.SSLSNIHostname},
			{"ssl_ciphers", b.SSLCiphers},
			{"min_tls_version", b.MinTLSVersion},
			{"max_tls_version", b.MaxTLSVersion},
			{"iam_vendor", b.IAMVendor},
			{"iam_region", b.IAMRegion},
			{"iam_product", b.IAMProduct},
			{"iam_role", b.IAMRole},
			{"iam_external_id", b.IAMExternalID},
		}

		var notCleared []string
		for _, f := range fields {
			if v := gofastly.ToValue(f.value); v != "" {
				if len(v) > 30 {
					v = v[:30] + "..."
				}
				notCleared = append(notCleared, fmt.Sprintf("%s=%q", f.name, v))
			}
		}
		if len(notCleared) > 0 {
			return fmt.Errorf("backend fields not cleared: %s", strings.Join(notCleared, ", "))
		}
		return nil
	}
}

// TestAccFastlyServiceVCLBackend_SSLEnablePQKEXLifecycle validates
// ssl_enable_pq_kex through create (omitted), updates to true, false, and
// true, and removal of the attribute, which resets it to null on the API.
func TestAccFastlyServiceVCLBackend_SSLEnablePQKEXLifecycle(t *testing.T) {
	var service gofastly.ServiceDetail
	serviceName := fmt.Sprintf("tf-test-%s", acctest.RandString(10))
	domainName := fmt.Sprintf("fastly-test.tf-%s.com", acctest.RandString(10))
	backendName := fmt.Sprintf("backend-tf-%s", acctest.RandString(10))
	backendAddress := "httpbin.org"

	step := func(value string, wantState string, wantAPI *bool) resource.TestStep {
		return resource.TestStep{
			Config: testAccServiceVCLBackendSSLEnablePQKEX(serviceName, domainName, backendAddress, backendName, value),
			Check: resource.ComposeTestCheckFunc(
				testAccCheckServiceExists("fastly_service_vcl.foo", &service),
				resource.TestCheckResourceAttr("fastly_service_vcl.foo", "backend.0.ssl_enable_pq_kex", wantState),
				testAccCheckFastlyServiceVCLBackendSSLEnablePQKEX(&service, backendName, wantAPI),
			),
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckServiceVCLDestroy,
		Steps: []resource.TestStep{
			step("", "default", nil),           // create (omitted)
			step("true", "true", new(true)),    // update to true
			step("false", "false", new(false)), // update to false
			step("true", "true", new(true)),    // update to true
			step("", "default", nil),           // remove attribute: API returns null
		},
	})
}

func testAccServiceVCLBackendSSLEnablePQKEX(serviceName, domainName, backendAddress, backendName, value string) string {
	attr := ""
	if value != "" {
		attr = fmt.Sprintf("\n    ssl_enable_pq_kex = %s", value)
	}
	return fmt.Sprintf(`
resource "fastly_service_vcl" "foo" {
  name = "%s"

  domain {
    name    = "%s"
    comment = "demo"
  }

  backend {
    address = "%s"
    name    = "%s"
    port    = 443%s
  }

  force_destroy = true
}`, serviceName, domainName, backendAddress, backendName, attr)
}

// testAccCheckFastlyServiceVCLBackendSSLEnablePQKEX checks the
// ssl_enable_pq_kex value stored on the API, where nil means null.
func testAccCheckFastlyServiceVCLBackendSSLEnablePQKEX(service *gofastly.ServiceDetail, name string, want *bool) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		conn := testAccProvider.Meta().(*APIClient).conn
		b, err := conn.GetBackend(context.TODO(), &gofastly.GetBackendInput{
			ServiceID:      gofastly.ToValue(service.ServiceID),
			ServiceVersion: gofastly.ToValue(service.ActiveVersion.Number),
			Name:           name,
		})
		if err != nil {
			return fmt.Errorf("error looking up Backend (%s): %s", name, err)
		}
		describe := func(v *bool) string {
			if v == nil {
				return "null"
			}
			return fmt.Sprint(*v)
		}
		if got := describe(b.SSLEnablePQKEX); got != describe(want) {
			return fmt.Errorf("bad ssl_enable_pq_kex on the API: want %s, got %s", describe(want), got)
		}
		return nil
	}
}
