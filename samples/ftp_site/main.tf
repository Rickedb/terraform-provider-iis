# iis_ftp_site
#
# An FTP site, with its bindings, SSL policy, authentication, authorization
# rules and the rest of its <ftpServer> configuration. Every attribute is
# spelled out below, defaults included, so this file doubles as a reference.
#
# The FTP publishing service has to be installed on the host first:
#   Install-WindowsFeature Web-Ftp-Server, Web-Ftp-Service, Web-Ftp-Ext
#
# FTP sites live in the same IIS:\Sites collection as web sites, so an FTP
# site and a web site cannot share a name. They need no application pool.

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

# A minimal FTP site: plain FTP, anonymous read-only access.
#
# IIS defaults an FTP site to requiring SSL on both channels, which needs a
# certificate. This sample allows plain FTP instead so it runs on a host with
# no certificate installed - see the "secure" site below for the other way.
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

  ssl {
    # SslAllow | SslRequire | SslRequireCredentialsOnly. IIS defaults to
    # SslRequire; plain FTP needs SslAllow.
    control_channel_policy = "SslAllow"

    # SslAllow | SslRequire | SslDeny. IIS defaults to SslRequire.
    data_channel_policy = "SslAllow"

    # Required by any policy other than SslAllow on both channels.
    certificate_thumbprint = ""

    # Store the certificate above lives in. Defaults to "MY".
    certificate_store_name = "MY"

    # Whether clients have to negotiate 128-bit SSL. Defaults to false.
    require_ssl128 = false
  }

  authentication {
    anonymous {
      enabled = true

      # The Windows account anonymous clients are mapped onto.
      username = "IUSR"
      password = ""

      # Domain a user name that carries none is looked up in.
      default_logon_domain = ""

      # Interactive | Batch | Network | ClearText. Defaults to ClearText.
      logon_method = "ClearText"
    }

    basic {
      enabled              = false
      default_logon_domain = ""
      logon_method         = "ClearText"
    }

    # Authenticates clients by the certificate they present on the SSL control
    # channel. Needs an SSL policy that requires encryption.
    client_certificate {
      enabled = false
    }
  }

  user_isolation {
    # None | StartInUsersDirectory | IsolateAllDirectories |
    # IsolateRootDirectoryOnly. "None" puts every user in the site root.
    mode = "None"
  }

  # Authorization rules, in the order IIS stores them. A site with no rules
  # lets nobody in, so an anonymous site needs at least one.
  authorization {
    # Allow | Deny. Defaults to Allow.
    access_type = "Allow"

    # "*" is all users, "?" is anonymous ones.
    users = ["*"]

    # Windows groups the rule applies to.
    roles = []

    # Read, Write, or both.
    permissions = ["Read"]
  }

  connections {
    max_connections          = 4294967295
    control_channel_timeout  = 120
    data_channel_timeout     = 30
    unauthenticated_timeout  = 30
    min_bytes_per_second     = 240
    max_bandwidth            = 4294967295
    reset_on_max_connections = false
    server_listen_backlog    = 60
  }

  messages {
    banner                      = "Sample FTP server"
    greeting                    = "Welcome."
    exit                        = "Goodbye."
    max_clients                 = "Too many clients, try again later."
    suppress_default_banner     = false
    allow_local_detailed_errors = true

    # Whether variables such as %UserName% are expanded before sending.
    expand_variables = false
  }

  file_handling {
    keep_partial_uploads           = false
    allow_replace_on_rename        = false
    allow_read_uploads_in_progress = false
  }

  firewall_support {
    # The address clients are told to open passive data connections to. Set it
    # to the firewall's external address when the server is behind NAT.
    external_ip4_address = ""
  }
}

# An authenticated, writable site, isolated per user.
#
# Basic authentication sends credentials in the clear, so this one requires SSL
# on the control channel - which means certificate_thumbprint has to name a
# certificate present in the store on the host. Fill it in before applying.
resource "iis_ftp_site" "secure" {
  name          = "sample-ftp-secure"
  physical_path = "C:\\inetpub\\ftproot\\sample-ftp-secure"

  binding {
    ip   = "*"
    port = 8122
  }

  ssl {
    control_channel_policy = "SslRequire"
    data_channel_policy    = "SslAllow"

    # Thumbprint of a certificate in LocalMachine\MY, e.g.
    #   Get-ChildItem Cert:\LocalMachine\My | Select-Object Thumbprint, Subject
    certificate_thumbprint = ""
    certificate_store_name = "MY"
  }

  authentication {
    anonymous {
      enabled = false
    }

    basic {
      enabled = true
    }
  }

  # Each user starts in, and is confined to, a directory named after them
  # below the site root - so C:\inetpub\ftproot\sample-ftp-secure\LocalUser\
  # has to hold a directory per account that may connect.
  user_isolation {
    mode = "IsolateAllDirectories"
  }

  # Rules are evaluated in the order declared. Everyone who authenticates may
  # read and write; the Guests group is kept out of writing regardless.
  authorization {
    access_type = "Allow"
    users       = ["*"]
    permissions = ["Read", "Write"]
  }

  authorization {
    access_type = "Deny"
    roles       = ["Guests"]
    permissions = ["Write"]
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
