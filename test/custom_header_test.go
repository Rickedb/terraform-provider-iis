//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccCustomHeader_basic(t *testing.T) {
	siteName := "tf-e2e-header-site"
	poolName := "tf-e2e-header-pool"
	headerName := "X-Tf-E2e-Test"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-header-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckCustomHeaderDestroy(siteName, "/", headerName),
		Steps: []resource.TestStep{
			{
				Config: testAccCustomHeaderConfig(siteName, poolName, physicalPath, headerName, "value-1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCustomHeaderExists("iis_custom_header.test"),
					resource.TestCheckResourceAttr("iis_custom_header.test", "name", headerName),
					resource.TestCheckResourceAttr("iis_custom_header.test", "value", "value-1"),
				),
			},
			{
				ResourceName:      "iis_custom_header.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCustomHeaderConfig(siteName, poolName, physicalPath, headerName, "value-2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCustomHeaderExists("iis_custom_header.test"),
					resource.TestCheckResourceAttr("iis_custom_header.test", "value", "value-2"),
				),
			},
		},
	})
}

// TestAccWebSite_customHeaders covers the custom_header block on a site, which
// configures the same IIS collection at the site root that the standalone
// resource above configures one entry at a time.
func TestAccWebSite_customHeaders(t *testing.T) {
	siteName := "tf-e2e-header-block-site"
	poolName := "tf-e2e-header-block-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-header-block-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteCustomHeadersConfig(siteName, poolName, physicalPath, `
  custom_header {
    name  = "X-Tf-E2e-One"
    value = "one"
  }

  custom_header {
    name  = "X-Tf-E2e-Two"
    value = "two"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "custom_header.#", "2"),
					testAccCheckCustomHeadersAre(siteName, map[string]string{
						"X-Tf-E2e-One": "one",
						"X-Tf-E2e-Two": "two",
					}),
				),
			},
			{
				ResourceName:      "iis_web_site.test",
				ImportState:       true,
				ImportStateId:     siteName,
				ImportStateVerify: true,
			},
			{
				// Drops one header and changes the other.
				Config: testAccWebSiteCustomHeadersConfig(siteName, poolName, physicalPath, `
  custom_header {
    name  = "X-Tf-E2e-One"
    value = "changed"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "custom_header.#", "1"),
					testAccCheckCustomHeadersAre(siteName, map[string]string{
						"X-Tf-E2e-One": "changed",
					}),
				),
			},
			{
				// Dropping the blocks takes the site's own headers away and
				// leaves the ones it inherits alone.
				Config: testAccWebSiteCustomHeadersConfig(siteName, poolName, physicalPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "custom_header.#", "0"),
					testAccCheckCustomHeadersAre(siteName, map[string]string{}),
				),
			},
		},
	})
}

func testAccWebSiteCustomHeadersConfig(siteName string, poolName string, physicalPath string, blocks string) string {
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
    port        = 7284
    host_header = "tf-e2e-header-block-site"
  }
%[4]s
}
`, siteName, poolName, physicalPath, blocks)
}

func testAccCustomHeaderConfig(siteName string, poolName string, physicalPath string, headerName string, value string) string {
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
    port        = 7278
    host_header = "tf-e2e-header-site"
  }
}

resource "iis_custom_header" "test" {
  web_site_name = iis_web_site.test.name
  path          = "/"
  name          = %[4]q
  value         = %[5]q
}
`, siteName, poolName, physicalPath, headerName, value)
}

func testAccCheckCustomHeaderExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		path := rs.Primary.Attributes["path"]
		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetCustomHeader(site, path, name); err != nil {
			return fmt.Errorf("custom header %q for %q/%q does not exist: %w", name, site, path, err)
		}

		return nil
	}
}

// testAccCheckCustomHeadersAre asserts the exact set of headers the given site
// declares at its root. Headers it inherits are not part of the comparison.
func testAccCheckCustomHeadersAre(siteName string, expected map[string]string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		headers, err := testAccClient().ListCustomHeaders(siteName, "/")
		if err != nil {
			return fmt.Errorf("could not read the custom headers of %q: %w", siteName, err)
		}

		if len(headers) != len(expected) {
			return fmt.Errorf("%q declares %d custom headers, expected %d", siteName, len(headers), len(expected))
		}

		for _, header := range headers {
			value, ok := expected[header.Name]
			if !ok {
				return fmt.Errorf("%q declares unexpected custom header %q", siteName, header.Name)
			}
			if value != header.Value {
				return fmt.Errorf("custom header %q of %q is %q, expected %q", header.Name, siteName, header.Value, value)
			}
		}

		return nil
	}
}

func testAccCheckCustomHeaderDestroy(site string, path string, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetCustomHeader(site, path, name); err == nil {
			return fmt.Errorf("custom header %q for %q/%q still exists", name, site, path)
		}

		return nil
	}
}
