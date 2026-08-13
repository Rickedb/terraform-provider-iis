//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccWebApplication_basic(t *testing.T) {
	siteName := "tf-e2e-web-app-site"
	poolName := "tf-e2e-web-app-pool"
	appName := "tf-e2e-app"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebApplicationDestroy(siteName, appName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebApplicationConfig(siteName, poolName, appName, `C:\inetpub\wwwroot\tf-e2e-web-app`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWebApplicationExists("iis_web_application.test"),
					resource.TestCheckResourceAttr("iis_web_application.test", "name", appName),
					resource.TestCheckResourceAttr("iis_web_application.test", "web_site_name", siteName),
					resource.TestCheckResourceAttr("iis_web_application.test", "physical_path", `C:\inetpub\wwwroot\tf-e2e-web-app`),
				),
			},
			{
				ResourceName:      "iis_web_application.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWebApplicationConfig(siteName, poolName, appName, `C:\inetpub\wwwroot\tf-e2e-web-app-2`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWebApplicationExists("iis_web_application.test"),
					resource.TestCheckResourceAttr("iis_web_application.test", "physical_path", `C:\inetpub\wwwroot\tf-e2e-web-app-2`),
				),
			},
		},
	})
}

// TestAccWebApplication_defaultDocuments covers the default_document block on
// an application, which configures the section at the application's own path
// instead of at the site root.
func TestAccWebApplication_defaultDocuments(t *testing.T) {
	siteName := "tf-e2e-app-defdoc-site"
	poolName := "tf-e2e-app-defdoc-pool"
	appName := "tf-e2e-app-defdoc"
	sitePath := `C:\inetpub\wwwroot\tf-e2e-app-defdoc-site`
	appPath := sitePath + `\` + appName

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, sitePath, appPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebApplicationDestroy(siteName, appName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebApplicationDefaultDocumentsConfig(siteName, poolName, appName, sitePath, appPath, `
  default_document {
    value = "tf-e2e-app-first.html"
  }

  default_document {
    value = "tf-e2e-app-second.html"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWebApplicationExists("iis_web_application.test"),
					resource.TestCheckResourceAttr("iis_web_application.test", "default_document.#", "2"),
					// Order is meaningful, and IIS stores these in the order it
					// will try them.
					testAccCheckDefaultDocumentsAre(siteName, appName, "tf-e2e-app-first.html", "tf-e2e-app-second.html"),
					// The application's entries are its own: the site above it
					// declares none of them.
					testAccCheckDefaultDocumentsAre(siteName, "/"),
				),
			},
			{
				ResourceName:      "iis_web_application.test",
				ImportState:       true,
				ImportStateId:     siteName + "_" + appName,
				ImportStateVerify: true,
			},
			{
				// Reorders the list and drops one entry.
				Config: testAccWebApplicationDefaultDocumentsConfig(siteName, poolName, appName, sitePath, appPath, `
  default_document {
    value = "tf-e2e-app-second.html"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_application.test", "default_document.#", "1"),
					testAccCheckDefaultDocumentsAre(siteName, appName, "tf-e2e-app-second.html"),
				),
			},
			{
				// Dropping the block takes the application's own entries away
				// and leaves the ones it inherits alone.
				Config: testAccWebApplicationDefaultDocumentsConfig(siteName, poolName, appName, sitePath, appPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_application.test", "default_document.#", "0"),
					testAccCheckDefaultDocumentsAre(siteName, appName),
					testAccCheckInheritedDefaultDocumentsIntact(siteName, appName),
				),
			},
		},
	})
}

func testAccWebApplicationDefaultDocumentsConfig(siteName string, poolName string, appName string, sitePath string, appPath string, blocks string) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                  = %[1]q
  physical_path         = %[4]q
  application_pool_name = iis_application_pool.test.name

  binding {
    ip          = "*"
    protocol    = "http"
    port        = 7280
    host_header = "tf-e2e-app-defdoc-site"
  }
}

resource "iis_web_application" "test" {
  name                  = %[3]q
  web_site_name         = iis_web_site.test.name
  application_pool_name = iis_application_pool.test.name
  physical_path         = %[5]q
%[6]s
}
`, siteName, poolName, appName, sitePath, appPath, blocks)
}

func testAccWebApplicationConfig(siteName string, poolName string, appName string, physicalPath string) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                  = %[1]q
  physical_path         = "C:\\inetpub\\wwwroot\\tf-e2e-web-app-site"
  application_pool_name = iis_application_pool.test.name

  binding {
    ip          = "*"
    protocol    = "http"
    port        = 7274
    host_header = "tf-e2e-web-app-site"
  }
}

resource "iis_web_application" "test" {
  name                   = %[3]q
  web_site_name          = iis_web_site.test.name
  application_pool_name  = iis_application_pool.test.name
  physical_path          = %[4]q
}
`, siteName, poolName, appName, physicalPath)
}

func testAccCheckWebApplicationExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		site := rs.Primary.Attributes["web_site_name"]
		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetWebApplication(site, name); err != nil {
			return fmt.Errorf("web application %q/%q does not exist: %w", site, name, err)
		}

		return nil
	}
}

func testAccCheckWebApplicationDestroy(site string, name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetWebApplication(site, name); err == nil {
			return fmt.Errorf("web application %q/%q still exists", site, name)
		}

		return nil
	}
}
