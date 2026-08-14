resource "iis_application_pool" "example" {
  name = "example-site-pool"
}

resource "iis_web_site" "example" {
  name                  = "example-site"
  physical_path         = "C:\\inetpub\\wwwroot\\example-site"
  application_pool_name = iis_application_pool.example.name

  binding {
    protocol    = "http"
    ip          = "*"
    port        = 80
    host_header = "example.local"
  }

  # HTTPS needs a certificate already installed in the LocalMachine\My store
  # of the remote host.
  binding {
    protocol               = "https"
    ip                     = "*"
    port                   = 443
    host_header            = "example.local"
    certificate_thumbprint = "0000000000000000000000000000000000000000"
    certificate_store_name = "My"
    require_sni            = true
  }

  # Requires IIS 10 version 1709 or newer.
  hsts {
    enabled                = true
    max_age                = 31536000
    include_subdomains     = true
    redirect_http_to_https = true
  }
}
