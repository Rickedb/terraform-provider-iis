# iis_authentication
#
# Configures the anonymous/Windows/Basic authentication section for a site or
# for a path under it. The section always exists in IIS, so destroying this
# resource resets it to the IIS defaults (anonymous on, Windows and Basic off)
# instead of removing anything.
#
# Windows and Basic authentication have to be installed on the host first:
#   Install-WindowsFeature Web-Windows-Auth, Web-Basic-Auth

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
  name = "sample-auth-pool"
}

resource "iis_web_site" "sample" {
  name                  = "sample-auth-site"
  physical_path         = "C:\\inetpub\\wwwroot\\sample-auth-site"
  application_pool_name = iis_application_pool.sample.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8084
    host_header = "sample-auth-site.local"
  }
}

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.sample.name
  application_pool_name = iis_application_pool.sample.name
  physical_path         = "C:\\inetpub\\wwwroot\\sample-auth-site\\api"
}

# Site root: public, anonymous access only.
resource "iis_authentication" "site_root" {
  # Required. Site the settings apply to; changing it recreates the resource.
  web_site_name = iis_web_site.sample.name

  # Application or virtual path the settings apply to. "/" (the default) is
  # the site root; changing it recreates the resource.
  path = "/"

  anonymous {
    enabled = true

    # Account IIS impersonates for anonymous requests. Leave empty for the
    # built-in IUSR account.
    username = ""
    password = ""
  }

  windows {
    enabled = false
  }

  basic {
    enabled              = false
    default_logon_domain = ""
    realm                = ""
  }
}

# /api: authenticated only, Windows first with Basic as a fallback.
resource "iis_authentication" "api" {
  web_site_name = iis_web_site.sample.name
  path          = "/api"

  anonymous {
    enabled = false
  }

  windows {
    enabled = true
  }

  basic {
    enabled = true

    # Domain assumed when the client sends a bare user name, and the realm
    # shown in the browser's credential prompt.
    default_logon_domain = "CONTOSO"
    realm                = "sample-auth-site.local"
  }

  # The application has to exist before its authentication section is written.
  depends_on = [iis_web_application.api]
}

output "api_authentication_id" {
  description = "Provider ID, in the form {site}_{path}."
  value       = iis_authentication.api.id
}
