//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccVirtualDirectory_basic(t *testing.T) {
	siteName := "tf-e2e-vdir-site"
	poolName := "tf-e2e-vdir-pool"
	vdirName := "tf-e2e-vdir"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckVirtualDirectoryDestroy(siteName, "/", vdirName),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualDirectoryConfig(siteName, poolName, vdirName, `C:\inetpub\wwwroot\tf-e2e-vdir`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualDirectoryExists("iis_virtual_directory.test"),
					resource.TestCheckResourceAttr("iis_virtual_directory.test", "name", vdirName),
					resource.TestCheckResourceAttr("iis_virtual_directory.test", "physical_path", `C:\inetpub\wwwroot\tf-e2e-vdir`),
				),
			},
			{
				ResourceName:      "iis_virtual_directory.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"password",
				},
			},
			{
				Config: testAccVirtualDirectoryConfig(siteName, poolName, vdirName, `C:\inetpub\wwwroot\tf-e2e-vdir-2`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVirtualDirectoryExists("iis_virtual_directory.test"),
					resource.TestCheckResourceAttr("iis_virtual_directory.test", "physical_path", `C:\inetpub\wwwroot\tf-e2e-vdir-2`),
				),
			},
		},
	})
}

func testAccVirtualDirectoryConfig(siteName string, poolName string, vdirName string, physicalPath string) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                  = %[1]q
  physical_path         = "C:\\inetpub\\wwwroot\\tf-e2e-vdir-site"
  application_pool_name = iis_application_pool.test.name

  binding {
    ip          = "*"
    protocol    = "http"
    port        = 7275
    host_header = "tf-e2e-vdir-site"
  }
}

resource "iis_virtual_directory" "test" {
  name             = %[3]q
  web_site_name    = iis_web_site.test.name
  application_path = "/"
  physical_path    = %[4]q
}
`, siteName, poolName, vdirName, physicalPath)
}

func testAccCheckVirtualDirectoryExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		applicationPath := rs.Primary.Attributes["application_path"]
		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetVirtualDirectory(site, applicationPath, name); err != nil {
			return fmt.Errorf("virtual directory %q/%q/%q does not exist: %w", site, applicationPath, name, err)
		}

		return nil
	}
}

func testAccCheckVirtualDirectoryDestroy(site string, applicationPath string, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetVirtualDirectory(site, applicationPath, name); err == nil {
			return fmt.Errorf("virtual directory %q/%q/%q still exists", site, applicationPath, name)
		}

		return nil
	}
}
