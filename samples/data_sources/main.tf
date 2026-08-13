# Data sources
#
# The provider exposes a data source for every resource it manages, for reading
# objects it did not create.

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

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.sample.name
  application_pool_name = data.iis_application_pool.default.name
  physical_path         = "C:\\inetpub\\wwwroot\\sample-datasource-site\\api"
}

# A site is read by name alone.
data "iis_web_site" "sample" {
  name = iis_web_site.sample.name
}

# An application is addressed below the site holding it, so both names are
# required.
data "iis_web_application" "api" {
  name          = iis_web_application.api.name
  web_site_name = iis_web_site.sample.name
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

output "sample_site_bindings" {
  description = "Bindings come back as a set of objects."
  value       = data.iis_web_site.sample.binding
}

output "api_physical_path" {
  value = data.iis_web_application.api.physical_path
}
