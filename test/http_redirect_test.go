//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccHttpRedirect_basic(t *testing.T) {
	siteName := "tf-e2e-redirect-site"
	poolName := "tf-e2e-redirect-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-redirect-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckHttpRedirectReset(siteName, "/"),
		Steps: []resource.TestStep{
			{
				Config: testAccHttpRedirectConfig(siteName, poolName, physicalPath, "https://example.com", 301),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHttpRedirectExists("iis_http_redirect.test"),
					resource.TestCheckResourceAttr("iis_http_redirect.test", "enabled", "true"),
					resource.TestCheckResourceAttr("iis_http_redirect.test", "destination", "https://example.com"),
					resource.TestCheckResourceAttr("iis_http_redirect.test", "http_response_code", "301"),
				),
			},
			{
				ResourceName:      "iis_http_redirect.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccHttpRedirectConfig(siteName, poolName, physicalPath, "https://example.org", 302),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHttpRedirectExists("iis_http_redirect.test"),
					resource.TestCheckResourceAttr("iis_http_redirect.test", "destination", "https://example.org"),
					resource.TestCheckResourceAttr("iis_http_redirect.test", "http_response_code", "302"),
				),
			},
		},
	})
}

// TestAccWebSite_httpRedirect covers the http_redirect block on a site, which
// configures the same IIS section at the site root that the standalone
// resource above configures at an arbitrary path.
func TestAccWebSite_httpRedirect(t *testing.T) {
	siteName := "tf-e2e-redirect-block-site"
	poolName := "tf-e2e-redirect-block-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-redirect-block-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteHttpRedirectConfig(siteName, poolName, physicalPath, `
  http_redirect {
    enabled            = true
    destination        = "https://example.com"
    http_response_code = 301
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "http_redirect.0.destination", "https://example.com"),
					resource.TestCheckResourceAttr("iis_web_site.test", "http_redirect.0.http_response_code", "301"),
					testAccCheckHttpRedirectIs(siteName, "https://example.com", 301),
				),
			},
			{
				ResourceName:      "iis_web_site.test",
				ImportState:       true,
				ImportStateId:     siteName,
				ImportStateVerify: true,
			},
			{
				Config: testAccWebSiteHttpRedirectConfig(siteName, poolName, physicalPath, `
  http_redirect {
    enabled            = true
    destination        = "https://example.org"
    http_response_code = 302
  }
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckHttpRedirectIs(siteName, "https://example.org", 302),
				),
			},
			{
				// Dropping the block puts the section back to IIS defaults.
				Config: testAccWebSiteHttpRedirectConfig(siteName, poolName, physicalPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "http_redirect.#", "0"),
					testAccCheckHttpRedirectReset(siteName, "/"),
				),
			},
		},
	})
}

func testAccWebSiteHttpRedirectConfig(siteName string, poolName string, physicalPath string, block string) string {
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
    port        = 7282
    host_header = "tf-e2e-redirect-block-site"
  }
%[4]s
}
`, siteName, poolName, physicalPath, block)
}

func testAccHttpRedirectConfig(siteName string, poolName string, physicalPath string, destination string, responseCode int) string {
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
    port        = 7277
    host_header = "tf-e2e-redirect-site"
  }
}

resource "iis_http_redirect" "test" {
  web_site_name       = iis_web_site.test.name
  path                = "/"
  enabled             = true
  destination         = %[4]q
  http_response_code  = %[5]d
}
`, siteName, poolName, physicalPath, destination, responseCode)
}

func testAccCheckHttpRedirectExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		path := rs.Primary.Attributes["path"]
		if _, err := testAccClient().GetHttpRedirect(site, path); err != nil {
			return fmt.Errorf("http redirect settings for %q/%q do not exist: %w", site, path, err)
		}

		return nil
	}
}

// testAccCheckHttpRedirectIs asserts what the given site declares at its root,
// whichever resource wrote it.
func testAccCheckHttpRedirectIs(siteName string, destination string, responseCode int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		httpRedirect, err := testAccClient().GetHttpRedirect(siteName, "/")
		if err != nil {
			return fmt.Errorf("could not read the http redirect for %q: %w", siteName, err)
		}

		if httpRedirect.Destination != destination || int(httpRedirect.HttpResponseCode) != responseCode {
			return fmt.Errorf("http redirect for %q is %q/%d, expected %q/%d",
				siteName, httpRedirect.Destination, httpRedirect.HttpResponseCode, destination, responseCode)
		}

		return nil
	}
}

// testAccCheckHttpRedirectReset verifies that, since deleting this resource
// resets the httpRedirect configuration section back to IIS defaults rather
// than removing it, the section reflects those defaults after destroy.
func testAccCheckHttpRedirectReset(site string, path string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		httpRedirect, err := testAccClient().GetHttpRedirect(site, path)
		if err != nil {
			return fmt.Errorf("http redirect settings for %q/%q could not be read: %w", site, path, err)
		}

		if httpRedirect.Enabled || httpRedirect.Destination != "" || httpRedirect.HttpResponseCode != 302 {
			return fmt.Errorf("http redirect settings for %q/%q were not reset to IIS defaults: %+v", site, path, httpRedirect)
		}

		return nil
	}
}
