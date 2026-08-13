# iis_application_pool
#
# Every optional attribute is spelled out below with the value the provider
# would have used anyway, so this file doubles as a reference of the defaults.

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
  # port     = 5985           # defaults to 5985, or 5986 when use_tls is true
  # use_tls  = false
  # insecure = false          # skip TLS validation; self-signed certs only
  # username = "Administrator"
  # password = "your-password-here"
}

resource "iis_application_pool" "sample" {
  # Required. Unique name of the pool, and the identifier IIS knows it by.
  # Changing it recreates the pool.
  name = "sample-pool"

  start_mode      = "OnDemand"   # OnDemand | AlwaysRunning
  pipeline_mode   = "Integrated" # Integrated | Classic
  runtime_version = "v4.0"       # v4.0 | v2.0 | "" (No Managed Code)
  enable_32bit    = false        # run the worker process in WOW64 mode
  queue_length    = 1000         # 10 - 65535 requests queued by HTTP.sys

  process_model {
    # LocalSystem | LocalService | NetworkService | SpecificUser | ApplicationPoolIdentity
    identity_type     = "ApplicationPoolIdentity"
    username          = "" # only used with identity_type = "SpecificUser"
    load_user_profile = true

    idle_timeout        = 20          # minutes, 0 - 43200 (0 disables the timeout)
    idle_timeout_action = "Terminate" # Terminate | Suspend
    max_processes       = 1           # > 1 turns the pool into a web garden

    pinging_enabled       = true
    pinging_interval      = 30 # seconds between health-monitoring pings
    pinging_response_time = 90 # seconds a worker has to answer a ping
    startup_time_limit    = 90 # seconds a worker has to start up
    shutdown_time_limit   = 90 # seconds a worker has to drain and stop
  }

  recycling {
    disable_overlapped_recycle       = false
    disable_recycle_on_config_change = false

    periodic_restart {
      private_memory = 1048576 # KB; 0 disables the limit
      request_limit  = 0       # requests before a recycle; 0 disables
      virtual_memory = 0       # KB; 0 disables the limit
    }
  }

  cpu {
    limit                      = 0          # 1/1000th of a percent; 0 means no limit
    action                     = "NoAction" # NoAction | KillW3wp | Throttle | ThrottleUnderLoad
    processor_affinity_enabled = false
    processor_affinity_mask32  = 0 # decimal value of the affinity bitmask
    processor_affinity_mask64  = 0
  }

  rapid_fail_protection {
    enabled     = true
    max_crashes = 5 # worker failures allowed before the pool is shut down

    orphan_worker_process_enabled = false
    orphan_action_exe             = "" # e.g. "C:\\Windows\\System32\\cmd.exe"
    orphan_action_params          = ""

    auto_shutdown_exe    = "" # run when rapid-fail protection shuts the pool down
    auto_shutdown_params = ""

    load_balancer_capabilities = "HttpLevel" # HttpLevel | TcpLevel
  }
}

# A pool running as a domain/local account instead of the pool identity. The
# account has to already exist on the remote host and have read access to the
# content it serves.
#
# Note: process_model.password is accepted by the schema but is not written to
# IIS today - set the account password on the pool by hand, or via a
# provisioner, after this resource is created.
resource "iis_application_pool" "specific_user" {
  name            = "sample-pool-specific-user"
  start_mode      = "AlwaysRunning"
  runtime_version = "" # No Managed Code, e.g. for .NET Core / out-of-process hosting

  process_model {
    identity_type     = "SpecificUser"
    username          = "CONTOSO\\svc-sample"
    load_user_profile = true
  }
}

output "sample_pool_id" {
  description = "Provider ID of the pool, which is its name."
  value       = iis_application_pool.sample.id
}

# The resource also exposes a `state` attribute, but the provider never fills
# it in today, so it always reads back empty. Use
#   go run ../../scripts/vmexec 'Get-WebAppPoolState -Name sample-pool'
# to check whether the pool is started.
