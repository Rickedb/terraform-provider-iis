//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDirectoryBrowsing_basic(t *testing.T) {
	siteName := "tf-e2e-dirbrowse-site"
	poolName := "tf-e2e-dirbrowse-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-dirbrowse-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckDirectoryBrowsingReset(siteName, "/"),
		Steps: []resource.TestStep{
			{
				Config: testAccDirectoryBrowsingConfig(siteName, poolName, physicalPath, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDirectoryBrowsingExists("iis_directory_browsing.test"),
					resource.TestCheckResourceAttr("iis_directory_browsing.test", "enabled", "true"),
				),
			},
			{
				ResourceName:      "iis_directory_browsing.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDirectoryBrowsingConfig(siteName, poolName, physicalPath, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDirectoryBrowsingExists("iis_directory_browsing.test"),
					resource.TestCheckResourceAttr("iis_directory_browsing.test", "enabled", "false"),
				),
			},
		},
	})
}

// TestAccWebSite_directoryBrowsing covers the directory_browsing block on a
// site, which configures the same IIS section at the site root that the
// standalone resource above configures at an arbitrary path.
func TestAccWebSite_directoryBrowsing(t *testing.T) {
	siteName := "tf-e2e-dirbrowse-block-site"
	poolName := "tf-e2e-dirbrowse-block-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-dirbrowse-block-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteDirectoryBrowsingConfig(siteName, poolName, physicalPath, `
  directory_browsing {
    enabled = true
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "directory_browsing.0.enabled", "true"),
					testAccCheckDirectoryBrowsingIs(siteName, true),
				),
			},
			{
				ResourceName:      "iis_web_site.test",
				ImportState:       true,
				ImportStateId:     siteName,
				ImportStateVerify: true,
			},
			{
				Config: testAccWebSiteDirectoryBrowsingConfig(siteName, poolName, physicalPath, `
  directory_browsing {
    enabled = false
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "directory_browsing.0.enabled", "false"),
					testAccCheckDirectoryBrowsingIs(siteName, false),
				),
			},
			{
				// Dropping the block puts the section back the way IIS has it.
				Config: testAccWebSiteDirectoryBrowsingConfig(siteName, poolName, physicalPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "directory_browsing.#", "0"),
					testAccCheckDirectoryBrowsingIs(siteName, false),
				),
			},
		},
	})
}

func testAccWebSiteDirectoryBrowsingConfig(siteName string, poolName string, physicalPath string, block string) string {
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
    port        = 7281
    host_header = "tf-e2e-dirbrowse-block-site"
  }
%[4]s
}
`, siteName, poolName, physicalPath, block)
}

func testAccDirectoryBrowsingConfig(siteName string, poolName string, physicalPath string, enabled bool) string {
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
    port        = 7279
    host_header = "tf-e2e-dirbrowse-site"
  }
}

resource "iis_directory_browsing" "test" {
  web_site_name = iis_web_site.test.name
  path          = "/"
  enabled       = %[4]t
}
`, siteName, poolName, physicalPath, enabled)
}

func testAccCheckDirectoryBrowsingExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		path := rs.Primary.Attributes["path"]
		if _, err := testAccClient().GetDirectoryBrowsing(site, path); err != nil {
			return fmt.Errorf("directory browsing settings for %q/%q do not exist: %w", site, path, err)
		}

		return nil
	}
}

// testAccCheckDirectoryBrowsingIs asserts what the given site declares at its
// root, whichever resource wrote it.
func testAccCheckDirectoryBrowsingIs(siteName string, expected bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		directoryBrowsing, err := testAccClient().GetDirectoryBrowsing(siteName, "/")
		if err != nil {
			return fmt.Errorf("could not read directory browsing for %q: %w", siteName, err)
		}

		if directoryBrowsing.Enabled != expected {
			return fmt.Errorf("directory browsing for %q is %t, expected %t", siteName, directoryBrowsing.Enabled, expected)
		}

		return nil
	}
}

// testAccCheckDirectoryBrowsingReset verifies that, since deleting this
// resource resets the directoryBrowse configuration section back to the
// IIS default rather than removing it, the section reflects that default
// (disabled) after destroy.
func testAccCheckDirectoryBrowsingReset(site string, path string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		directoryBrowsing, err := testAccClient().GetDirectoryBrowsing(site, path)
		if err != nil {
			return fmt.Errorf("directory browsing settings for %q/%q could not be read: %w", site, path, err)
		}

		if directoryBrowsing.Enabled {
			return fmt.Errorf("directory browsing settings for %q/%q were not reset to the IIS default", site, path)
		}

		return nil
	}
}
