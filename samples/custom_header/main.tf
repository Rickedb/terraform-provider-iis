# iis_custom_header
#
# Adds an entry to the httpProtocol/customHeaders collection, i.e. a response
# header IIS sends on every request for the site or path.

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

resource "iis_application_pool" "sample" {
  name = "sample-header-pool"
}

resource "iis_web_site" "sample" {
  name                  = "sample-header-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-header-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8086
    host_header = "sample-header-site.local"
  }
}

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.sample.name
  application_pool_name = iis_application_pool.sample.name
  physical_path         = "C:\\inetpub\\wwwroot\\sample-header-site\\api"
}

resource "iis_custom_header" "x_frame_options" {
  # Required. Site the header is added to; changing it recreates the resource.
  web_site_name = iis_web_site.sample.name

  # Application or virtual path the header applies to. "/" (the default) is
  # the site root; changing it recreates the resource.
  path = "/"

  # Required. Header name. It is the key of the collection entry, so changing
  # it recreates the resource.
  name = "X-Frame-Options"

  # Required. Header value; can be changed in place.
  value = "SAMEORIGIN"
}

# Several headers at once. Terraform keys each instance by header name.
resource "iis_custom_header" "security" {
  for_each = {
    "X-Content-Type-Options" = "nosniff"
    "Referrer-Policy"        = "strict-origin-when-cross-origin"
    "X-Sample-Environment"   = "staging"
  }

  web_site_name = iis_web_site.sample.name
  path          = "/"
  name          = each.key
  value         = each.value
}

# A header scoped to one application instead of the whole site.
resource "iis_custom_header" "api_version" {
  web_site_name = iis_web_site.sample.name
  path          = iis_web_application.api.name
  name          = "X-Api-Version"
  value         = "2"
}

output "x_frame_options_header_id" {
  description = "Provider ID, in the form {site}_{path}_{name}."
  value       = iis_custom_header.x_frame_options.id
}
