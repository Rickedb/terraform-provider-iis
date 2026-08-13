//go:build e2e

package test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccWebSite_basic(t *testing.T) {
	siteName := "tf-e2e-web-site"
	poolName := "tf-e2e-web-site-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-web-site`

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckWebSiteDestroy(siteName),
			// Destroying a site takes its content directory with it.
			testAccCheckPathAbsent(physicalPath),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteConfig(siteName, poolName, physicalPath, 7272),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWebSiteExists("iis_web_site.test"),
					resource.TestCheckResourceAttr("iis_web_site.test", "name", siteName),
					resource.TestCheckResourceAttr("iis_web_site.test", "binding.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("iis_web_site.test", "binding.*", map[string]string{
						"port": "7272",
					}),
				),
			},
			{
				ResourceName:      "iis_web_site.test",
				ImportStateId:     siteName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccWebSiteConfig(siteName, poolName, physicalPath, 7273),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWebSiteExists("iis_web_site.test"),
					resource.TestCheckTypeSetElemNestedAttrs("iis_web_site.test", "binding.*", map[string]string{
						"port": "7273",
					}),
				),
			},
		},
	})
}

// TestAccWebSite_bindings covers changing how many bindings a site has, in both
// directions. IIS never lets a site go without a binding, so a site always
// starts out with one and the last one can never be removed: bindings have to
// be replaced as a whole, or the ones that should have been dropped stay behind
// next to the ones being added.
func TestAccWebSite_bindings(t *testing.T) {
	siteName := "tf-e2e-web-site-bindings"
	poolName := "tf-e2e-web-site-bindings-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-web-site-bindings`

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteBindingsConfig(siteName, poolName, physicalPath, 7280),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "binding.#", "1"),
					testAccCheckWebSiteBindingPorts(siteName, 7280),
				),
			},
			{
				Config: testAccWebSiteBindingsConfig(siteName, poolName, physicalPath, 7280, 7281, 7282),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "binding.#", "3"),
					testAccCheckWebSiteBindingPorts(siteName, 7280, 7281, 7282),
				),
			},
			{
				// Down to a single binding on a port none of the previous ones
				// used, so a leftover cannot pass for the binding that was kept.
				Config: testAccWebSiteBindingsConfig(siteName, poolName, physicalPath, 7283),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "binding.#", "1"),
					testAccCheckWebSiteBindingPorts(siteName, 7283),
				),
			},
		},
	})
}

func testAccWebSiteConfig(siteName string, poolName string, physicalPath string, port int) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                   = %[1]q
  physical_path          = %[3]q
  application_pool_name  = iis_application_pool.test.name

  binding {
    ip          = "*"
    protocol    = "http"
    port        = %[4]d
    host_header = "tf-e2e-web-site"
  }
}
`, siteName, poolName, physicalPath, port)
}

func testAccWebSiteBindingsConfig(siteName string, poolName string, physicalPath string, ports ...int) string {
	var bindings strings.Builder
	for _, port := range ports {
		bindings.WriteString(fmt.Sprintf(`
  binding {
    ip       = "*"
    protocol = "http"
    port     = %d
  }
`, port))
	}

	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name = %[2]q
}

resource "iis_web_site" "test" {
  name                   = %[1]q
  physical_path          = %[3]q
  application_pool_name  = iis_application_pool.test.name
%[4]s}
`, siteName, poolName, physicalPath, bindings.String())
}

// testAccCheckWebSiteBindingPorts asserts what the remote IIS host actually has
// bound for the site, which is where a leftover binding shows up: Terraform
// state only reflects what was asked for.
func testAccCheckWebSiteBindingPorts(siteName string, ports ...int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		webSite, err := testAccClient().GetWebSite(siteName)
		if err != nil {
			return fmt.Errorf("web site %q does not exist: %w", siteName, err)
		}

		got := make([]int, 0, len(webSite.Bindings))
		for _, binding := range webSite.Bindings {
			got = append(got, binding.Port)
		}
		sort.Ints(got)

		want := append([]int(nil), ports...)
		sort.Ints(want)

		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("web site %q is bound to ports %v, want %v", siteName, got, want)
		}

		return nil
	}
}

func testAccCheckWebSiteExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetWebSite(name); err != nil {
			return fmt.Errorf("web site %q does not exist: %w", name, err)
		}

		return nil
	}
}

func testAccCheckWebSiteDestroy(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetWebSite(name); err == nil {
			return fmt.Errorf("web site %q still exists", name)
		}

		return nil
	}
}
