# iis_directory_browsing
#
# Turns the directoryBrowse section on or off for a site or a path under it.
# The section always exists in IIS, so destroying this resource resets it to
# the IIS default (disabled) instead of removing anything.
#
# The Directory Browsing role feature has to be installed on the host first:
#   Install-WindowsFeature Web-Dir-Browsing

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
  name = "sample-browsing-pool"
}

resource "iis_web_site" "sample" {
  name                  = "sample-browsing-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-browsing-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8087
    host_header = "sample-browsing-site.local"
  }
}

resource "iis_virtual_directory" "downloads" {
  name             = "downloads"
  web_site_name    = iis_web_site.sample.name
  application_path = "/"
  physical_path    = "C:\\inetpub\\wwwroot\\sample-browsing-site\\downloads"
}

# Site root: keep listings off, the IIS default.
resource "iis_directory_browsing" "site_root" {
  # Required. Site the setting applies to; changing it recreates the resource.
  web_site_name = iis_web_site.sample.name

  # Application or virtual path the setting applies to. "/" (the default) is
  # the site root; changing it recreates the resource.
  path = "/"

  enabled = false
}

# /downloads: list the files in the folder when no default document matches.
resource "iis_directory_browsing" "downloads" {
  web_site_name = iis_web_site.sample.name
  path          = iis_virtual_directory.downloads.name
  enabled       = true
}

output "downloads_directory_browsing_id" {
  description = "Provider ID, in the form {site}_{path}."
  value       = iis_directory_browsing.downloads.id
}
