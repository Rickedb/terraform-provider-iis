# iis_http_redirect
#
# Configures the httpRedirect section for a site or a path under it. The
# section always exists in IIS, so destroying this resource resets it to the
# IIS default (disabled) instead of removing anything.
#
# The HTTP Redirection role feature has to be installed on the host first:
#   Install-WindowsFeature Web-Http-Redirect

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
  name = "sample-redirect-pool"
}

# A site whose only job is to send visitors somewhere else.
resource "iis_web_site" "legacy" {
  name                  = "sample-redirect-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-redirect-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8085
    host_header = "sample-legacy.local"
  }
}

resource "iis_http_redirect" "legacy_site" {
  # Required. Site the redirect applies to; changing it recreates the resource.
  web_site_name = iis_web_site.legacy.name

  # Application or virtual path the redirect applies to. "/" (the default) is
  # the site root; changing it recreates the resource.
  path = "/"

  enabled = true

  # Where requests go. With exact_destination = false the rest of the
  # requested URL is appended to this value.
  destination = "https://www.example.com/"

  # true sends every request to destination verbatim, dropping the original
  # path and query string.
  exact_destination = false

  # true redirects only requests for content *below* the directory, leaving
  # requests for the directory itself alone.
  child_only = false

  # 301 (Permanent) | 302 (Found) | 307 (Temporary) | 308 (Permanent Redirect)
  http_response_code = 301
}

# A single moved path, sent to its exact new location. `path` has to resolve
# to something IIS knows about - an application or a virtual directory - so
# the virtual directory is created here too.
resource "iis_virtual_directory" "old_docs" {
  name             = "old-docs"
  web_site_name    = iis_web_site.legacy.name
  application_path = "/"
  physical_path    = "C:\\inetpub\\wwwroot\\sample-redirect-site\\old-docs"
}

resource "iis_http_redirect" "moved_path" {
  web_site_name      = iis_web_site.legacy.name
  path               = iis_virtual_directory.old_docs.name
  enabled            = true
  destination        = "https://docs.example.com/index.html"
  exact_destination  = true
  child_only         = false
  http_response_code = 308
}

output "legacy_redirect_id" {
  description = "Provider ID, in the form {site}_{path}."
  value       = iis_http_redirect.legacy_site.id
}
