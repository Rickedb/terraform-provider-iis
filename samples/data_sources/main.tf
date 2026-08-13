# Data sources
#
# The provider exposes four data sources for reading objects it does not
# manage. Two of them work today; the other two are documented at the bottom
# of this file with the errors they currently produce.

terraform {
  required_version = ">= 1.0"

  required_providers {
    iis = {
      source  = "local/rickedb/iis"
      version = "0.1.0"
    }
  }
}

# Connection settings fall back to the IIS_HOSTNAME, IIS_PORT, IIS_USE_TLS,
# IIS_INSECURE, IIS_USERNAME and IIS_PASSWORD environment variables, so this
# block can stay empty when those are exported.
provider "iis" {
  # hostname = "10.0.0.10"
  # username = "Administrator"
  # password = "your-password-here"
}

# Read a pool that already exists on the host - here the one IIS ships with.
data "iis_application_pool" "default" {
  name = "DefaultAppPool"
}

# Attach a new site to that existing pool instead of declaring the pool here.
resource "iis_web_site" "sample" {
  name                  = "sample-datasource-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-datasource-site"
  application_pool_name = data.iis_application_pool.default.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8089
    host_header = "sample-datasource-site.local"
  }
}

resource "iis_virtual_directory" "assets" {
  name             = "assets"
  web_site_name    = iis_web_site.sample.name
  application_path = "/"
  physical_path    = "C:\\inetpub\\wwwroot\\sample-datasource-site\\assets"
}

# All three of name, web_site_name and application_path are required.
data "iis_virtual_directory" "assets" {
  name             = iis_virtual_directory.assets.name
  web_site_name    = iis_web_site.sample.name
  application_path = "/"
}

output "default_pool_pipeline_mode" {
  value = data.iis_application_pool.default.pipeline_mode
}

output "default_pool_identity_type" {
  description = "Nested blocks come back as single-element lists."
  value       = data.iis_application_pool.default.process_model[0].identity_type
}

output "default_pool_recycling" {
  value = data.iis_application_pool.default.recycling[0]
}

output "assets_physical_path" {
  value = data.iis_virtual_directory.assets.physical_path
}

# --------------------------------------------------------------------------
# Not usable yet
# --------------------------------------------------------------------------

# iis_web_site: reading one fails because the read path writes the site's
# bindings into state while the data source schema has no `binding` attribute:
#
#   Error: Invalid address to set: []string{"binding"}
#
# data "iis_web_site" "existing" {
#   name = "Default Web Site"
# }

# iis_web_application: `web_site_name` is marked computed on the data source,
# so there is no way to say which site to look in:
#
#   Error: Value for unconfigurable attribute
#   Can't configure a value for "web_site_name".
#
# ...and leaving it out makes the provider query with an empty site name.
#
# data "iis_web_application" "existing" {
#   name          = "api"
#   web_site_name = "Default Web Site"
# }
