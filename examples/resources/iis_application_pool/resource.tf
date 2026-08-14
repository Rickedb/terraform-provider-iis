resource "iis_application_pool" "example" {
  name            = "example-pool"
  start_mode      = "AlwaysRunning"
  pipeline_mode   = "Integrated"
  runtime_version = "v4.0"

  process_model {
    identity_type     = "ApplicationPoolIdentity"
    load_user_profile = true
    idle_timeout      = 20
  }

  recycling {
    periodic_restart {
      private_memory = 1048576 # KB
    }
  }

  rapid_fail_protection {
    enabled     = true
    max_crashes = 5
  }
}

# A pool running as a specific account. The account has to already exist on the
# remote host; note that `process_model.password` is accepted by the schema but
# is not written to IIS today.
resource "iis_application_pool" "specific_user" {
  name            = "example-pool-specific-user"
  runtime_version = "" # No Managed Code

  process_model {
    identity_type = "SpecificUser"
    username      = "CONTOSO\\svc-example"
  }
}
