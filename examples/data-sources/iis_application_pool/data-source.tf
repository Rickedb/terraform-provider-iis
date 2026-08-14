# Read a pool that already exists on the host — here the one IIS ships with.
data "iis_application_pool" "default" {
  name = "DefaultAppPool"
}

output "default_pool_pipeline_mode" {
  value = data.iis_application_pool.default.pipeline_mode
}

# Nested blocks come back as single-element lists.
output "default_pool_identity_type" {
  value = data.iis_application_pool.default.process_model[0].identity_type
}
