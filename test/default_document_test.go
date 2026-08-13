//go:build e2e

package test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// TestAccWebSite_defaultDocuments covers the default_document block on a site,
// which configures the list at the site root. The same block on an application
// is covered by TestAccWebApplication_defaultDocuments.
func TestAccWebSite_defaultDocuments(t *testing.T) {
	siteName := "tf-e2e-defdoc-site"
	poolName := "tf-e2e-defdoc-pool"
	physicalPath := `C:\inetpub\wwwroot\tf-e2e-defdoc-site`

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccResetSite(t, siteName, poolName, physicalPath)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckWebSiteDestroy(siteName),
		Steps: []resource.TestStep{
			{
				Config: testAccWebSiteDefaultDocumentsConfig(siteName, poolName, physicalPath, `
  default_document {
    value = "tf-e2e-first.html"
  }

  default_document {
    value = "tf-e2e-second.html"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "default_document.#", "2"),
					// Order is meaningful, and IIS stores these in the order it
					// will try them.
					testAccCheckDefaultDocumentsAre(siteName, "/", "tf-e2e-first.html", "tf-e2e-second.html"),
				),
			},
			{
				ResourceName:      "iis_web_site.test",
				ImportState:       true,
				ImportStateId:     siteName,
				ImportStateVerify: true,
			},
			{
				// Reversing the blocks has to reverse the stored list, since
				// nothing but the order decides which document IIS serves.
				Config: testAccWebSiteDefaultDocumentsConfig(siteName, poolName, physicalPath, `
  default_document {
    value = "tf-e2e-second.html"
  }

  default_document {
    value = "tf-e2e-first.html"
  }
`),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDefaultDocumentsAre(siteName, "/", "tf-e2e-second.html", "tf-e2e-first.html"),
				),
			},
			{
				// Dropping the blocks takes the site's own entries away and
				// leaves the ones it inherits alone.
				Config: testAccWebSiteDefaultDocumentsConfig(siteName, poolName, physicalPath, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("iis_web_site.test", "default_document.#", "0"),
					testAccCheckDefaultDocumentsAre(siteName, "/"),
					testAccCheckInheritedDefaultDocumentsIntact(siteName, "/"),
				),
			},
		},
	})
}

func testAccWebSiteDefaultDocumentsConfig(siteName string, poolName string, physicalPath string, blocks string) string {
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
    port        = 7283
    host_header = "tf-e2e-defdoc-site"
  }
%[4]s
}
`, siteName, poolName, physicalPath, blocks)
}

// testAccCheckDefaultDocumentsAre asserts the exact list, in order, that the
// given location declares for itself - the site root, or an application below
// it. Documents inherited from a parent are not part of the comparison.
func testAccCheckDefaultDocumentsAre(siteName string, path string, expected ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		values, err := testAccClient().ListDefaultDocuments(siteName, path)
		if err != nil {
			return fmt.Errorf("could not read the default documents of %q/%q: %w", siteName, path, err)
		}

		if strings.Join(values, ",") != strings.Join(expected, ",") {
			return fmt.Errorf("default documents of %q/%q are [%s], expected [%s]",
				siteName, path, strings.Join(values, ", "), strings.Join(expected, ", "))
		}

		return nil
	}
}

// testAccCheckInheritedDefaultDocumentsIntact guards the thing that makes these
// blocks awkward: managing a location's own entries must never disturb the ones
// it inherits from applicationHost.config, or - for an application - from the
// site above it.
func testAccCheckInheritedDefaultDocumentsIntact(siteName string, path string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		psPath := fmt.Sprintf(`IIS:\Sites\%s`, siteName)
		if trimmed := strings.Trim(path, "/"); trimmed != "" {
			psPath = fmt.Sprintf(`%s\%s`, psPath, trimmed)
		}

		script := fmt.Sprintf(`
			Get-WebConfiguration -Filter "/system.webServer/defaultDocument/files/add[@value='index.html']" -PSPath '%s' | Select-Object -Property value | ConvertTo-Json -Compress
		`, psPath)

		output, err := testAccClient().ExecuteQuery(script)
		if err != nil {
			return fmt.Errorf("could not read the inherited default documents of %q/%q: %w", siteName, path, err)
		}

		if !strings.Contains(string(*output), "index.html") {
			return fmt.Errorf("%q/%q no longer inherits index.html as a default document; managing its own entries clobbered the inherited ones", siteName, path)
		}

		return nil
	}
}
