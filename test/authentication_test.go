//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// There is deliberately no test for the authentication block on iis_web_site,
// the counterpart of the per-block tests in the other files here. IIS locks
// anonymousAuthentication and basicAuthentication at the server level by
// default, so writing them from a site fails until the host unlocks them, and
// this suite is not in the business of reconfiguring the server. The standalone
// resource below is exercised against the sections the host does allow.
func TestAccAuthentication_basic(t *testing.T) {
	siteName := "tf-e2e-auth-site"
	poolName := "tf-e2e-auth-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-auth-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAuthenticationReset(siteName, "/"),
		Steps: []resource.TestStep{
			{
				Config: testAccAuthenticationConfig(siteName, poolName, physicalPath, false, true, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAuthenticationExists("iis_authentication.test"),
					resource.TestCheckResourceAttr("iis_authentication.test", "anonymous.0.enabled", "false"),
					resource.TestCheckResourceAttr("iis_authentication.test", "windows.0.enabled", "true"),
					resource.TestCheckResourceAttr("iis_authentication.test", "basic.0.enabled", "true"),
				),
			},
			{
				ResourceName:      "iis_authentication.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"anonymous.0.password",
				},
			},
			{
				Config: testAccAuthenticationConfig(siteName, poolName, physicalPath, true, false, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAuthenticationExists("iis_authentication.test"),
					resource.TestCheckResourceAttr("iis_authentication.test", "anonymous.0.enabled", "true"),
					resource.TestCheckResourceAttr("iis_authentication.test", "windows.0.enabled", "false"),
					resource.TestCheckResourceAttr("iis_authentication.test", "basic.0.enabled", "false"),
				),
			},
		},
	})
}

func testAccAuthenticationConfig(siteName string, poolName string, physicalPath string, anonymousEnabled bool, windowsEnabled bool, basicEnabled bool) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                  = %[1]q
  physical_path         = %[3]q
  application_pool_name = iis_application_pool.test.name

  binding {
    ip          = "*"
    protocol    = "http"
    port        = 7276
    host_header = "tf-e2e-auth-site"
  }
}

resource "iis_authentication" "test" {
  web_site_name = iis_web_site.test.name
  path          = "/"

  anonymous {
    enabled = %[4]t
  }

  windows {
    enabled = %[5]t
  }

  basic {
    enabled = %[6]t
  }
}
`, siteName, poolName, physicalPath, anonymousEnabled, windowsEnabled, basicEnabled)
}

func testAccCheckAuthenticationExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		path := rs.Primary.Attributes["path"]
		if _, err := testAccClient().GetAuthentication(site, path); err != nil {
			return fmt.Errorf("authentication settings for %q/%q do not exist: %w", site, path, err)
		}

		return nil
	}
}

// testAccCheckAuthenticationReset verifies that, since deleting this resource
// resets the authentication configuration section back to IIS defaults
// rather than removing it, the section reflects those defaults after
// destroy (anonymous enabled, Windows/Basic disabled).
func testAccCheckAuthenticationReset(site string, path string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		authentication, err := testAccClient().GetAuthentication(site, path)
		if err != nil {
			return fmt.Errorf("authentication settings for %q/%q could not be read: %w", site, path, err)
		}

		if !authentication.Anonymous.Enabled || authentication.Windows.Enabled || authentication.Basic.Enabled {
			return fmt.Errorf("authentication settings for %q/%q were not reset to IIS defaults: %+v", site, path, authentication)
		}

		return nil
	}
}
