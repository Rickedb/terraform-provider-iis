# iis_ftp_site
#
# An FTP site, with its physical path and its bindings. Every attribute is
# spelled out below, defaults included, so this file doubles as a reference.
#
# The FTP publishing service has to be installed on the host first:
#   Install-WindowsFeature Web-Ftp-Server, Web-Ftp-Service, Web-Ftp-Ext
#
# FTP sites live in the same IIS:\Sites collection as web sites, so an FTP
# site and a web site cannot share a name. They need no application pool.
#
# The rest of the <ftpServer> configuration - SSL policy, authentication,
# authorization rules, user isolation and so on - is not managed by this
# provider yet, so a new site keeps whatever IIS defaults to. Note that IIS
# defaults an FTP site to requiring SSL on both channels and to authorizing
# nobody, so a site created here is not reachable until those are configured
# out of band.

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

resource "iis_ftp_site" "public" {
  # Required. Unique across all sites, FTP and web alike; changing it
  # recreates the site.
  name = "sample-ftp-public"

  # Required. Created on the host, with IIS_IUSRS granted full control, when
  # it does not exist yet.
  physical_path = "C:\\inetpub\\ftproot\\sample-ftp-public"

  # Credentials to impersonate when reading the physical path. Empty (the
  # default) uses the pass-through authentication IIS defaults to.
  username = ""
  password = ""

  # Whether the site starts with the FTP service. Defaults to true.
  server_auto_start = true

  # Whether file names are exchanged with clients as UTF-8. Defaults to true.
  allow_utf8 = true

  # At least one binding. Repeat the block for several; they are replaced as a
  # whole on every change, so the ones listed here are the ones the site ends
  # up with.
  binding {
    # IP address to listen on. "*" (the default) is every unassigned address.
    ip = "*"

    # Port to listen on. Defaults to 21.
    port = 8121

    # Host name clients must connect with, so several sites can share an IP
    # and port. Empty by default; needs an FTP client that supports virtual
    # host names.
    host_header = ""
  }
}

# A second site on its own port, bound to a single address.
resource "iis_ftp_site" "internal" {
  name          = "sample-ftp-internal"
  physical_path = "C:\\inetpub\\ftproot\\sample-ftp-internal"

  binding {
    ip   = "*"
    port = 8122
  }
}

# Reads an FTP site that already exists on the host.
data "iis_ftp_site" "public" {
  name = iis_ftp_site.public.name
}

output "public_ftp_site_id" {
  description = "The numeric site ID IIS assigned, used in its log file directory names."
  value       = iis_ftp_site.public.id
}

output "public_ftp_site_state" {
  description = "Whether the site is started."
  value       = data.iis_ftp_site.public.state
}
