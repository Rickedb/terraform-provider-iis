output "portal_site_id" {
  description = "Numeric site ID IIS assigned to the portal site."
  value       = iis_web_site.portal.id
}

output "portal_site_state" {
  description = "Current state of the portal site (Started/Stopped)."
  value       = iis_web_site.portal.state
}

output "portal_url" {
  description = "URL the portal site answers on."
  value       = "http://${var.host_header}:${var.http_port}/"
}

output "ftp_url" {
  description = "URL the FTP site answers on."
  value       = "ftp://${var.host_header}:${var.ftp_port}/"
}

output "application_pools" {
  description = "Names of the application pools created here."
  value = [
    iis_application_pool.web.name,
    iis_application_pool.api.name,
    iis_application_pool.legacy.name,
  ]
}

output "api_application_path" {
  description = "URL path of the API application, as reported by IIS."
  value       = iis_web_application.api.path
}

output "api_physical_path" {
  description = "Physical path behind /api, read back through the data source."
  value       = data.iis_web_application.api.physical_path
}

output "portal_bindings" {
  description = "Bindings of the portal site, read back through the data source."
  value       = data.iis_web_site.portal.binding
}

output "api_pool_identity" {
  description = "Identity the API pool runs as, read back through the data source."
  value       = data.iis_application_pool.api.process_model[0].identity_type
}
