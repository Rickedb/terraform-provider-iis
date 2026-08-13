//go:build e2e

package test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccApplicationPool_basic(t *testing.T) {
	poolName := "tf-e2e-app-pool"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckApplicationPoolDestroy(poolName),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationPoolConfig(poolName, "Classic", 1000),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationPoolExists("iis_application_pool.test"),
					resource.TestCheckResourceAttr("iis_application_pool.test", "name", poolName),
					resource.TestCheckResourceAttr("iis_application_pool.test", "pipeline_mode", "Classic"),
					resource.TestCheckResourceAttr("iis_application_pool.test", "queue_length", "1000"),
				),
			},
			{
				ResourceName:      "iis_application_pool.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccApplicationPoolConfig(poolName, "Integrated", 2000),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationPoolExists("iis_application_pool.test"),
					resource.TestCheckResourceAttr("iis_application_pool.test", "pipeline_mode", "Integrated"),
					resource.TestCheckResourceAttr("iis_application_pool.test", "queue_length", "2000"),
				),
			},
		},
	})
}

func testAccApplicationPoolConfig(name string, pipelineMode string, queueLength int) string {
	return fmt.Sprintf(`
resource "iis_application_pool" "test" {
  name          = %[1]q
  pipeline_mode = %[2]q
  queue_length  = %[3]d
}
`, name, pipelineMode, queueLength)
}

func testAccCheckApplicationPoolExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		name := rs.Primary.Attributes["name"]
		if _, err := testAccClient().GetAppPool(name); err != nil {
			return fmt.Errorf("application pool %q does not exist: %w", name, err)
		}

		return nil
	}
}

func testAccCheckApplicationPoolDestroy(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, err := testAccClient().GetAppPool(name); err == nil {
			return fmt.Errorf("application pool %q still exists", name)
		}

		return nil
	}
}
