# default_document
#
# The ordered list of files IIS serves when a request targets a directory
# instead of naming a file. IIS configures it per location, so it is a nested
# block on the resource that owns the location: iis_web_site for a site root,
# iis_web_application for an application below it.
#
# Repeat the block to declare several. The order given is the order IIS tries
# them, ahead of the ones the location inherits - Default.htm, Default.asp,
# index.htm, index.html and iisstart.htm come from machine config, and are left
# alone. Leaving every block out inherits the list untouched.
#
# The Default Document role feature has to be installed on the host first:
#   Install-WindowsFeature Web-Default-Doc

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
  name = "sample-defdoc-pool"
}

resource "iis_web_site" "sample" {
  name                  = "sample-defdoc-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-defdoc-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8088
    host_header = "sample-defdoc-site.local"
  }

  # Tried first for requests to the site root.
  default_document {
    value = "home.html"
  }

  # Then this one, and only then the inherited list.
  default_document {
    value = "dashboard.aspx"
  }
}

# An application configures its own list rather than the site's, and what it
# declares here is tried ahead of whatever it inherits from the site above it.
resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.sample.name
  application_pool_name = iis_application_pool.sample.name
  physical_path         = "C:\\inetpub\\wwwroot\\sample-defdoc-site\\api"

  default_document {
    value = "swagger.html"
  }
}

output "site_default_documents" {
  description = "The site's own default documents, in the order IIS tries them."
  value       = [for document in iis_web_site.sample.default_document : document.value]
}

output "api_default_documents" {
  description = "The application's own default documents."
  value       = [for document in iis_web_application.api.default_document : document.value]
}
