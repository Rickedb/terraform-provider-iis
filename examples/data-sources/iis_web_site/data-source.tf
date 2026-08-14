# A site is read by name alone.
data "iis_web_site" "example" {
  name = "Default Web Site"
}

# Bindings come back as a set of objects.
output "example_site_bindings" {
  value = data.iis_web_site.example.binding
}
