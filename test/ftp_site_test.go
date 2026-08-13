//go:build e2e

package test

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccFtpSite_basic(t *testing.T) {
	siteName := "tf-e2e-ftp-site"
	physicalPath := `C:\inetpub\tf-e2e-ftp-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetFtpSite(t, siteName)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFtpSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccFtpSiteConfig(siteName, physicalPath, 7290),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFtpSiteExists("iis_ftp_site.test"),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "name", siteName),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "physical_path", physicalPath),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "binding.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("iis_ftp_site.test", "binding.*", map[string]string{
						"port": "7290",
					}),
				),
			},
			{
				ResourceName:      "iis_ftp_site.test",
				ImportStateId:     siteName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFtpSiteConfig(siteName, physicalPath, 7291),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckFtpSiteExists("iis_ftp_site.test"),
					testAccCheckFtpSiteBindingPorts(siteName, 7291),
				),
			},
		},
	})
}

// TestAccFtpSite_bindings covers changing how many bindings an FTP site has, in
// both directions, for the same reason TestAccWebSite_bindings does: IIS never
// lets a site go without a binding, so they have to be replaced as a whole or
// the ones that should have been dropped stay behind.
func TestAccFtpSite_bindings(t *testing.T) {
	siteName := "tf-e2e-ftp-site-bindings"
	physicalPath := `C:\inetpub\tf-e2e-ftp-site-bindings`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetFtpSite(t, siteName)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFtpSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccFtpSiteBindingsConfig(siteName, physicalPath, 7295),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "binding.#", "1"),
					testAccCheckFtpSiteBindingPorts(siteName, 7295),
				),
			},
			{
				Config: testAccFtpSiteBindingsConfig(siteName, physicalPath, 7295, 7296, 7297),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "binding.#", "3"),
					testAccCheckFtpSiteBindingPorts(siteName, 7295, 7296, 7297),
				),
			},
			{
				// Down to a single binding on a port none of the previous ones
				// used, so a leftover cannot pass for the binding that was kept.
				Config: testAccFtpSiteBindingsConfig(siteName, physicalPath, 7298),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "binding.#", "1"),
					testAccCheckFtpSiteBindingPorts(siteName, 7298),
				),
			},
		},
	})
}

func testAccFtpSiteConfig(siteName string, physicalPath string, port int) string {
	return fmt.Sprintf(`
resource "iis_ftp_site" "test" {
  name          = %[1]q
  physical_path = %[2]q

  binding {
    ip   = "*"
    port = %[3]d
  }
}
`, siteName, physicalPath, port)
}

func testAccFtpSiteBindingsConfig(siteName string, physicalPath string, ports ...int) string {
	var bindings strings.Builder
	for _, port := range ports {
		bindings.WriteString(fmt.Sprintf(`
  binding {
    ip   = "*"
    port = %d
  }
`, port))
	}

	return fmt.Sprintf(`
resource "iis_ftp_site" "test" {
  name          = %[1]q
  physical_path = %[2]q
%[3]s}
`, siteName, physicalPath, bindings.String())
}

// testAccCheckFtpSiteBindingPorts asserts what the remote host actually has
// bound for the site, which is where a leftover binding shows up: Terraform
// state only reflects what was asked for.
func testAccCheckFtpSiteBindingPorts(siteName string, ports ...int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ftpSite, err := testAccClient().GetFtpSite(siteName)
		if err != nil {
			return fmt.Errorf("FTP site %q does not exist: %w", siteName, err)
		}

		got := make([]int, 0, len(ftpSite.Bindings))
		for _, binding := range ftpSite.Bindings {
			got = append(got, binding.Port)
		}
		sort.Ints(got)

		want := append([]int(nil), ports...)
		sort.Ints(want)

		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("FTP site %q is bound to ports %v, want %v", siteName, got, want)
		}

		return nil
	}
}

func testAccCheckFtpSiteExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetFtpSite(name); err != nil {
			return fmt.Errorf("FTP site %q does not exist: %w", name, err)
		}

		return nil
	}
}

func testAccCheckFtpSiteDestroy(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetFtpSite(name); err == nil {
			return fmt.Errorf("FTP site %q still exists", name)
		}

		return nil
	}
}

// testAccResetFtpSite removes whatever an earlier run left behind for the given
// FTP site, the way testAccResetSite does for web sites.
func testAccResetFtpSite(t *testing.T, siteName string) {
	t.Helper()

	script := fmt.Sprintf(`
		Import-Module WebAdministration;
		if (Test-Path ('IIS:\Sites\' + %[1]s)) { Remove-Website -Name %[1]s };
	`, psQuote(siteName))

	// Removing things only if they are present is idempotent, so unlike
	// agent.Client this can retry a transport hiccup that has nothing to do
	// with what is under test.
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		if _, err = testAccClient().Execute(script); err == nil {
			return
		}
		time.Sleep(time.Duration(attempt) * 300 * time.Millisecond)
	}

	t.Fatalf("failed to reset leftover state for FTP site %s: %s", siteName, err)
}
