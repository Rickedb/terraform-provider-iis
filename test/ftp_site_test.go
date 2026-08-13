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
					resource.TestCheckResourceAttr("iis_ftp_site.test", "binding.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("iis_ftp_site.test", "binding.*", map[string]string{
						"port": "7290",
					}),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "ssl.0.control_channel_policy", "SslAllow"),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "authentication.0.basic.0.enabled", "true"),
					resource.TestCheckResourceAttr("iis_ftp_site.test", "user_isolation.0.mode", "None"),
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

// TestAccFtpSite_authorization covers the rules collection, which IIS keeps in
// a <location> tag of applicationHost.config rather than on the site element:
// adding rules, replacing them, and taking them all away again.
func TestAccFtpSite_authorization(t *testing.T) {
	siteName := "tf-e2e-ftp-site-authorization"
	physicalPath := `C:\inetpub\tf-e2e-ftp-site-authorization`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetFtpSite(t, siteName)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckFtpSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccFtpSiteAuthorizationConfig(siteName, physicalPath, `
  authorization {
    access_type = "Allow"
    users       = ["*"]
    permissions = ["Read"]
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "authorization.#", "1"),
					testAccCheckFtpAuthorizationRules(siteName, "Allow:*::Read"),
				),
			},
			{
				Config: testAccFtpSiteAuthorizationConfig(siteName, physicalPath, `
  authorization {
    access_type = "Allow"
    users       = ["*"]
    permissions = ["Read", "Write"]
  }

  authorization {
    access_type = "Deny"
    roles       = ["Guests"]
    permissions = ["Write"]
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "authorization.#", "2"),
					testAccCheckFtpAuthorizationRules(siteName, "Allow:*::Read,Write", "Deny::Guests:Write"),
				),
			},
			{
				// Removing the block entirely has to clear the rules from the
				// host, not just from state.
				Config: testAccFtpSiteAuthorizationConfig(siteName, physicalPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_ftp_site.test", "authorization.#", "0"),
					testAccCheckFtpAuthorizationRules(siteName),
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

  # The IIS default requires SSL on both channels, which needs a certificate
  # this host is not guaranteed to have.
  ssl {
    control_channel_policy = "SslAllow"
    data_channel_policy    = "SslAllow"
  }

  authentication {
    basic {
      enabled = true
    }
  }

  user_isolation {
    mode = "None"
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

  ssl {
    control_channel_policy = "SslAllow"
    data_channel_policy    = "SslAllow"
  }
%[3]s}
`, siteName, physicalPath, bindings.String())
}

func testAccFtpSiteAuthorizationConfig(siteName string, physicalPath string, rules string) string {
	return fmt.Sprintf(`
resource "iis_ftp_site" "test" {
  name          = %[1]q
  physical_path = %[2]q

  binding {
    ip   = "*"
    port = 7299
  }

  ssl {
    control_channel_policy = "SslAllow"
    data_channel_policy    = "SslAllow"
  }
%[3]s}
`, siteName, physicalPath, rules)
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

// testAccCheckFtpAuthorizationRules asserts the rules the host holds for the
// site, each rendered as "accessType:users:roles:permissions".
func testAccCheckFtpAuthorizationRules(siteName string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rules, err := testAccClient().ListFtpAuthorizationRules(siteName)
		if err != nil {
			return fmt.Errorf("could not read the FTP authorization rules of %q: %w", siteName, err)
		}

		got := make([]string, 0, len(rules))
		for _, rule := range rules {
			got = append(got, fmt.Sprintf("%s:%s:%s:%s", rule.AccessType,
				strings.Join(rule.Users, ","), strings.Join(rule.Roles, ","), strings.Join(rule.Permissions, ",")))
		}

		sort.Strings(got)
		sorted := append([]string(nil), want...)
		sort.Strings(sorted)

		if !reflect.DeepEqual(got, sorted) {
			return fmt.Errorf("FTP site %q authorizes %v, want %v", siteName, got, sorted)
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
//
// An FTP site's leftovers are different: it has no application pool and keeps
// nothing in a web.config, but its authorization rules live in a <location> tag
// of applicationHost.config that Remove-Website does not take with it. A run
// that died between creating the site and destroying it would otherwise leave
// the next run's site authorizing whatever the previous one did.
func testAccResetFtpSite(t *testing.T, siteName string) {
	t.Helper()

	script := fmt.Sprintf(`
		Import-Module WebAdministration;
		Clear-WebConfiguration -Filter "/system.ftpServer/security/authorization" -PSPath 'IIS:\' -Location %[1]s;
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
