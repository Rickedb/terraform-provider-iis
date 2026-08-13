terraform {
  required_version = ">= 1.0"

  required_providers {
    iis = {
      source  = "local/rickedb/iis"
      version = "0.1.0"
    }
  }
}

# All six attributes fall back to the matching IIS_* environment variable
# (IIS_HOSTNAME, IIS_PORT, IIS_USE_TLS, IIS_INSECURE, IIS_USERNAME,
# IIS_PASSWORD), so the whole block can be reduced to `provider "iis" {}` when
# those are exported instead of passed as variables.
provider "iis" {
  hostname = var.iis_hostname
  port     = var.iis_port
  use_tls  = var.iis_use_tls
  insecure = var.iis_insecure
  username = var.iis_username
  password = var.iis_password
}
