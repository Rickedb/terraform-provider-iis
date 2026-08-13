# iis_web_site
#
# A site needs an application pool, so one is created here as well. Every
# optional attribute is spelled out with the value the provider would have
# used anyway, so this file doubles as a reference of the defaults.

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
  name = "sample-site-pool"
}

resource "iis_web_site" "sample" {
  # Required. Unique site name; changing it recreates the site.
  name = "sample-site"

  # Required. Must be a Windows drive path (backslashes only). The provider
  # creates the directory on the remote host when it does not exist yet.
  physical_path = "C:\\inetpub\\wwwroot\\sample-site"

  # Required. The pool must already exist - the provider checks it before
  # creating the site.
  application_pool_name = iis_application_pool.sample.name

  # Identity impersonated when IIS reads the physical path. Leave empty to use
  # the application pool identity / pass-through authentication.
  username = ""
  password = ""

  # At least one binding. This is a set, so repeat the block for each one.
  binding {
    protocol    = "http" # http | https
    ip          = "*"    # "*" listens on every address
    port        = 8080   # 1 - 65535
    host_header = "sample-site.local"

    # HTTPS-only attributes, ignored for http bindings.
    certificate_thumbprint = ""
    certificate_store_name = "My"
    require_sni            = false
  }

  # A second binding without a host header, answering any name on that port.
  binding {
    protocol    = "http"
    ip          = "*"
    port        = 8081
    host_header = ""
  }

  # HTTPS binding. Uncomment once a certificate with this thumbprint is
  # installed in the LocalMachine\My store of the remote host.
  # binding {
  #   protocol               = "https"
  #   ip                     = "*"
  #   port                   = 443
  #   host_header            = "sample-site.local"
  #   certificate_thumbprint = "0000000000000000000000000000000000000000"
  #   certificate_store_name = "My"
  #   require_sni            = true
  # }

  # Failed request tracing. Enabling it also needs the "Tracing" IIS role
  # feature installed on the host.
  trace_failed_requests_logging {
    enabled       = false
    directory     = "%SystemDrive%\\inetpub\\logs\\FailedReqLogFiles"
    max_log_files = 50
  }

  # HTTP Strict Transport Security. Only meaningful for sites with an HTTPS
  # binding, and requires IIS 10 version 1709 or newer.
  hsts {
    enabled                = false
    max_age                = 0 # seconds, e.g. 31536000 for a year
    include_subdomains     = false
    preload                = false
    redirect_http_to_https = false
  }
}

output "sample_site_id" {
  description = "Numeric site ID IIS assigned, used in log/trace directory names."
  value       = iis_web_site.sample.id
}

output "sample_site_state" {
  description = "Current state of the site as reported by IIS (Started/Stopped)."
  value       = iis_web_site.sample.state
}
