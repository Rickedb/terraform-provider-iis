//go:build e2e

package test

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// testAccProviderFactories is shared across all acceptance tests in this
// package, as required by the terraform-plugin-sdk/v2 acceptance testing
// framework.
var testAccProviderFactories = map[string]func() (*schema.Provider, error){
	"iis": func() (*schema.Provider, error) {
		return iis.Provider(), nil
	},
}

// testAccPreCheck ensures TF_ACC and the required IIS_* connection env vars
// are set before any acceptance test runs. Terraform's own SDK skips
// acceptance tests unless TF_ACC is set, but we double-check the connection
// env vars here so failures are clear rather than a generic connect error.
func testAccPreCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless TF_ACC is set")
	}

	required := []string{"IIS_HOSTNAME", "IIS_USERNAME", "IIS_PASSWORD"}
	for _, name := range required {
		if os.Getenv(name) == "" {
			t.Fatalf("%s must be set for acceptance tests", name)
		}
	}
}

// testAccClient builds an agent.Client from the same IIS_* environment
// variables used to configure the provider under test, for use in
// CheckDestroy/CheckFunc assertions that need to talk to the remote host
// directly instead of through Terraform state.
func testAccClient() *agent.Client {
	port, _ := parseIntEnv("IIS_PORT")
	useTLS := parseBoolEnv("IIS_USE_TLS")
	insecure := parseBoolEnv("IIS_INSECURE")

	return &agent.Client{
		Hostname: os.Getenv("IIS_HOSTNAME"),
		Username: os.Getenv("IIS_USERNAME"),
		Password: os.Getenv("IIS_PASSWORD"),
		Port:     port,
		UseTLS:   useTLS,
		Insecure: insecure,
	}
}
