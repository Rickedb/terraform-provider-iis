# Complete sample - every resource this provider exposes, wired together into
# one deployment:
#
#   sample-portal (site, :8090)
#   |- /                 static content in the shared web pool
#   |- /api              application in its own always-running pool
#   \- /legacy           application in a Classic/.NET 2.0/32-bit pool
#
#   sample-files (FTP site, :8121)
#   \- /                 content served over FTP
#
# Applying this creates real sites, pools and directories on the remote host.

locals {
  site_name     = "${var.name_prefix}-portal"
  ftp_site_name = "${var.name_prefix}-files"

  # Content directories. The provider creates any that do not exist yet.
  site_root       = "${var.physical_root}\\${local.site_name}"
  api_root        = "${var.physical_root}\\${local.site_name}\\api"
  legacy_app_root = "${var.physical_root}\\${local.site_name}\\legacy"
  ftp_root        = "${var.ftp_physical_root}\\${local.ftp_site_name}"
}

# --------------------------------------------------------------------------
# Application pools
# --------------------------------------------------------------------------

# Static content and everything not carved out into its own application.
resource "iis_application_pool" "web" {
  name            = "${var.name_prefix}-web-pool"
  start_mode      = "OnDemand"
  pipeline_mode   = "Integrated"
  runtime_version = "v4.0"
  queue_length    = 1000

  process_model {
    identity_type       = "ApplicationPoolIdentity"
    load_user_profile   = true
    idle_timeout        = 20
    idle_timeout_action = "Terminate"
    max_processes       = 1
  }

  recycling {
    periodic_restart {
      private_memory = 1048576
      request_limit  = 0
      virtual_memory = 0
    }
  }
}

# The API is kept warm and hosted out of process, so it needs no managed
# runtime and should never be idled out.
resource "iis_application_pool" "api" {
  name            = "${var.name_prefix}-api-pool"
  start_mode      = "AlwaysRunning"
  pipeline_mode   = "Integrated"
  runtime_version = "" # No Managed Code
  queue_length    = 5000

  process_model {
    identity_type         = "ApplicationPoolIdentity"
    load_user_profile     = true
    idle_timeout          = 0 # never idle out
    max_processes         = 1
    pinging_enabled       = true
    pinging_interval      = 30
    pinging_response_time = 90
    startup_time_limit    = 120
    shutdown_time_limit   = 120
  }

  recycling {
    disable_overlapped_recycle = false

    periodic_restart {
      private_memory = 2097152 # recycle above 2 GB private bytes
      request_limit  = 0
      virtual_memory = 0
    }
  }

  cpu {
    limit  = 80000 # 80% of CPU time
    action = "ThrottleUnderLoad"
  }

  rapid_fail_protection {
    enabled                    = true
    max_crashes                = 5
    load_balancer_capabilities = "TcpLevel" # drop the connection so a LB fails over
  }
}

# An old ASP.NET 2.0 application that still needs Classic mode and WOW64.
resource "iis_application_pool" "legacy" {
  name            = "${var.name_prefix}-legacy-pool"
  pipeline_mode   = "Classic"
  runtime_version = "v2.0"
  enable_32bit    = true

  process_model {
    identity_type = "NetworkService"
    idle_timeout  = 60
  }
}

# --------------------------------------------------------------------------
# Sites
# --------------------------------------------------------------------------

resource "iis_web_site" "portal" {
  name                  = local.site_name
  physical_path         = local.site_root
  application_pool_name = iis_application_pool.web.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = var.http_port
    host_header = var.host_header
  }

  # Also answer requests that arrive without a host header, e.g. by IP.
  binding {
    protocol = "http"
    ip       = "*"
    port     = var.http_port
  }

  # Add an HTTPS binding once a certificate is installed on the host, then
  # turn on the hsts block below.
  # binding {
  #   protocol               = "https"
  #   ip                     = "*"
  #   port                   = 443
  #   host_header            = var.host_header
  #   certificate_thumbprint = "0000000000000000000000000000000000000000"
  #   certificate_store_name = "My"
  #   require_sni            = true
  # }

  trace_failed_requests_logging {
    enabled       = true
    directory     = "%SystemDrive%\\inetpub\\logs\\FailedReqLogFiles"
    max_log_files = 50
  }

  hsts {
    enabled                = false # needs an HTTPS binding to be useful
    max_age                = 31536000
    include_subdomains     = true
    preload                = false
    redirect_http_to_https = false
  }
}

# Content the same deployment publishes over FTP. FTP sites share the
# IIS:\Sites collection with web sites, so this name has to be unique across
# both, and it needs no application pool.
resource "iis_ftp_site" "files" {
  name          = local.ftp_site_name
  physical_path = local.ftp_root

  server_auto_start = true
  allow_utf8        = true

  binding {
    ip   = "*"
    port = var.ftp_port
  }
}

# --------------------------------------------------------------------------
# Applications
# --------------------------------------------------------------------------

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.portal.name
  application_pool_name = iis_application_pool.api.name
  physical_path         = local.api_root
}

resource "iis_web_application" "legacy" {
  name                  = "legacy"
  web_site_name         = iis_web_site.portal.name
  application_pool_name = iis_application_pool.legacy.name
  physical_path         = local.legacy_app_root
}

# --------------------------------------------------------------------------
# Reading existing infrastructure back
# --------------------------------------------------------------------------

# Data sources look up objects the configuration does not own. Here they read
# back what was just created, which is also a quick way to see the shape of
# the data they return.
data "iis_application_pool" "api" {
  name = iis_application_pool.api.name
}

data "iis_web_site" "portal" {
  name = iis_web_site.portal.name
}

data "iis_web_application" "api" {
  name          = iis_web_application.api.name
  web_site_name = iis_web_site.portal.name
}
