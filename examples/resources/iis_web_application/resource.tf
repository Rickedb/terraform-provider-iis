resource "iis_application_pool" "api" {
  name       = "example-api-pool"
  start_mode = "AlwaysRunning"
}

resource "iis_web_site" "example" {
  name                  = "example-site"
  physical_path         = "C:\\inetpub\\wwwroot\\example-site"
  application_pool_name = iis_application_pool.api.name

  binding {
    protocol = "http"
    ip       = "*"
    port     = 80
  }
}

# The name is the URL segment, so this application answers on
# http://example.local/api.
resource "iis_web_application" "api" {
  name                  = "api"
  web_site_name         = iis_web_site.example.name
  application_pool_name = iis_application_pool.api.name
  physical_path         = "C:\\inetpub\\wwwroot\\example-site\\api"
}
