# iis_web_application
#
# An application is a URL path under a site, served from its own physical
# path and (optionally) its own application pool. The site and both pools are
# created here so the sample stands on its own.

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

resource "iis_application_pool" "site" {
  name = "sample-app-site-pool"
}

# Applications are commonly isolated in their own pool.
resource "iis_application_pool" "api" {
  name       = "sample-app-api-pool"
  start_mode = "AlwaysRunning"
}

resource "iis_web_site" "sample" {
  name                  = "sample-app-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-app-site"
  application_pool_name = iis_application_pool.site.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8082
    host_header = "sample-app-site.local"
  }
}

resource "iis_web_application" "api" {
  # Required. The name is the URL segment: this application answers on
  # http://sample-app-site.local:8082/api. Changing it recreates the app.
  name = "api"

  # Required. Site the application lives under; changing it recreates the app.
  web_site_name = iis_web_site.sample.name

  # Required. The pool must already exist - the provider checks it before
  # creating the application.
  application_pool_name = iis_application_pool.api.name

  # Required. Windows drive path (backslashes only), created on the remote
  # host when missing.
  physical_path = "C:\\inetpub\\wwwroot\\sample-app-site\\api"
}

output "api_application_path" {
  description = "URL path IIS serves the application on, e.g. /api."
  value       = iis_web_application.api.path
}
