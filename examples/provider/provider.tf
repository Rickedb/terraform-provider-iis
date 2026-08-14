# Every attribute falls back to the matching IIS_* environment variable
# (IIS_HOSTNAME, IIS_PORT, IIS_USE_TLS, IIS_INSECURE, IIS_USERNAME,
# IIS_PASSWORD), so the block can be left empty when those are exported.
provider "iis" {
  hostname = "10.0.0.10"
  username = "Administrator"
  password = var.iis_password

  # port     = 5985  # defaults to 5985, or 5986 when use_tls is true
  # use_tls  = false
  # insecure = false # skip TLS validation; self-signed certificates only
}
