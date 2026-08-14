# An application is addressed below the site holding it, so both names are
# required.
data "iis_web_application" "api" {
  name          = "api"
  web_site_name = "Default Web Site"
}

output "api_physical_path" {
  value = data.iis_web_application.api.physical_path
}
