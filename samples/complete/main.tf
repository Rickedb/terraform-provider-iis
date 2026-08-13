# Complete sample - every resource this provider exposes, wired together into
# one deployment:
#
#   sample-portal (site, :8090)
#   |- /                 static content, anonymous, security headers
#   |- /assets           virtual directory, directory browsing on
#   |- /api              application in its own always-running pool,
#   |                    Windows + Basic authentication
#   |  \- /api/uploads   virtual directory served from outside the web root
#   \- /legacy           application in a Classic/.NET 2.0/32-bit pool
#
#   sample-legacy (site, :8091)
#   \- /                 redirects everything to the portal
#
# Applying this creates real sites, pools and directories on the remote host.

locals {
  site_name        = "${var.name_prefix}-portal"
  legacy_site_name = "${var.name_prefix}-legacy"

  # Content directories. The provider creates any that do not exist yet.
  site_root       = "${var.physical_root}\\${local.site_name}"
  legacy_root     = "${var.physical_root}\\${local.legacy_site_name}"
  api_root        = "${var.physical_root}\\${local.site_name}\\api"
  legacy_app_root = "${var.physical_root}\\${local.site_name}\\legacy"
  assets_root     = "${var.physical_root}\\${local.site_name}\\assets"
  uploads_root    = "${var.physical_root}\\${local.site_name}\\api\\uploads"

  security_headers = {
    "X-Content-Type-Options" = "nosniff"
    "X-Frame-Options"        = "SAMEORIGIN"
    "Referrer-Policy"        = "strict-origin-when-cross-origin"
  }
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

  # The ordered list of files served when a request targets a directory. IIS
  # already inherits Default.htm, Default.asp, index.htm, index.html and
  # iisstart.htm from machine config; these are tried ahead of those.
  default_document {
    value = "home.html"
  }

  default_document {
    value = "dashboard.aspx"
  }
}

# The old host name, kept alive only to send visitors to the portal.
resource "iis_web_site" "legacy" {
  name                  = local.legacy_site_name
  physical_path         = local.legacy_root
  application_pool_name = iis_application_pool.web.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = var.legacy_http_port
    host_header = var.legacy_host_header
  }
}

# --------------------------------------------------------------------------
# Applications and virtual directories
# --------------------------------------------------------------------------

resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.portal.name
  application_pool_name = iis_application_pool.api.name
  physical_path         = local.api_root

  # Default documents are configured per location, so the application declares
  # its own instead of taking the portal's.
  default_document {
    value = "swagger.html"
  }
}

resource "iis_web_application" "legacy" {
  name                  = "legacy"
  web_site_name         = iis_web_site.portal.name
  application_pool_name = iis_application_pool.legacy.name
  physical_path         = local.legacy_app_root
}

# Static assets, served straight off the site root.
resource "iis_virtual_directory" "assets" {
  name             = "assets"
  web_site_name    = iis_web_site.portal.name
  application_path = "/"
  physical_path    = local.assets_root
}

# Uploads live under the API application. Point physical_path at a data
# volume or a UNC share and set username/password when the pool identity
# cannot reach it.
resource "iis_virtual_directory" "api_uploads" {
  name             = "uploads"
  web_site_name    = iis_web_site.portal.name
  application_path = iis_web_application.api.name
  physical_path    = local.uploads_root

  username = ""
  password = ""
}

# --------------------------------------------------------------------------
# Authentication
# --------------------------------------------------------------------------

# The portal itself is public.
resource "iis_authentication" "portal" {
  web_site_name = iis_web_site.portal.name
  path          = "/"

  anonymous {
    enabled  = true
    username = "" # built-in IUSR
    password = ""
  }

  windows {
    enabled = false
  }

  basic {
    enabled = false
  }
}

# The API is not.
resource "iis_authentication" "api" {
  web_site_name = iis_web_site.portal.name
  path          = iis_web_application.api.name

  anonymous {
    enabled = false
  }

  windows {
    enabled = true
  }

  basic {
    enabled              = true
    default_logon_domain = var.logon_domain
    realm                = var.host_header
  }
}

# --------------------------------------------------------------------------
# Response headers
# --------------------------------------------------------------------------

resource "iis_custom_header" "security" {
  for_each = local.security_headers

  web_site_name = iis_web_site.portal.name
  path          = "/"
  name          = each.key
  value         = each.value
}

resource "iis_custom_header" "environment" {
  web_site_name = iis_web_site.portal.name
  path          = "/"
  name          = "X-Sample-Environment"
  value         = var.environment
}

resource "iis_custom_header" "api_version" {
  web_site_name = iis_web_site.portal.name
  path          = iis_web_application.api.name
  name          = "X-Api-Version"
  value         = "2"
}

# --------------------------------------------------------------------------
# Directory browsing
# --------------------------------------------------------------------------

# Off at the root, the IIS default, stated explicitly so drift is corrected.
resource "iis_directory_browsing" "portal" {
  web_site_name = iis_web_site.portal.name
  path          = "/"
  enabled       = false
}

# On for /assets, so the folder listing is browsable.
resource "iis_directory_browsing" "assets" {
  web_site_name = iis_web_site.portal.name
  path          = iis_virtual_directory.assets.name
  enabled       = true
}

# --------------------------------------------------------------------------
# Redirects
# --------------------------------------------------------------------------

# Everything on the old host name moves to the portal, permanently, keeping
# the requested path.
resource "iis_http_redirect" "legacy" {
  web_site_name      = iis_web_site.legacy.name
  path               = "/"
  enabled            = true
  destination        = "http://${var.host_header}:${var.http_port}/"
  exact_destination  = false
  child_only         = false
  http_response_code = 301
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

data "iis_virtual_directory" "assets" {
  name             = iis_virtual_directory.assets.name
  web_site_name    = iis_web_site.portal.name
  application_path = "/"
}
