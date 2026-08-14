data "iis_ftp_site" "example" {
  name = "example-ftp"
}

output "example_ftp_site_state" {
  value = data.iis_ftp_site.example.state
}
