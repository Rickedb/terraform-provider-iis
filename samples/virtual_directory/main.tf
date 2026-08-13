# iis_virtual_directory
#
# A virtual directory maps a URL segment to a physical path without making it
# a separate application. It can hang off the site root or off an application.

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
  name = "sample-vdir-pool"
}

resource "iis_web_site" "sample" {
  name                  = "sample-vdir-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-vdir-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8083
    host_header = "sample-vdir-site.local"
  }
}

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.sample.name
  application_pool_name = iis_application_pool.sample.name
  physical_path         = "C:\\inetpub\\wwwroot\\sample-vdir-site\\api"
}

# Virtual directory on the site root: served at /assets.
resource "iis_virtual_directory" "assets" {
  # Required. URL segment of the virtual directory; changing it recreates it.
  name = "assets"

  # Required. Site it belongs to; changing it recreates it.
  web_site_name = iis_web_site.sample.name

  # Required. Application it hangs off. "/" is the site root application;
  # changing it recreates the virtual directory.
  application_path = "/"

  # Required. Windows drive path (backslashes only). The provider creates the
  # directory and grants IIS_IUSRS full control over it when it is missing.
  physical_path = "D:\\content\\sample-assets"

  # Optional identity impersonated when IIS reads the physical path - useful
  # when the content lives on a UNC share or outside the web root. Leave both
  # empty for pass-through authentication.
  username = ""
  password = ""
}

# Virtual directory under an application: served at /api/uploads.
resource "iis_virtual_directory" "api_uploads" {
  name             = "uploads"
  web_site_name    = iis_web_site.sample.name
  application_path = iis_web_application.api.name
  physical_path    = "D:\\content\\sample-uploads"
}

output "assets_virtual_directory_id" {
  description = "Provider ID, in the form {site}_{application_path}_{name}."
  value       = iis_virtual_directory.assets.id
}
