variable "iis_hostname" {
  description = "Hostname or IP of the Windows host running IIS, reachable over WinRM."
  type        = string
}

variable "iis_username" {
  description = "Account used to authenticate over WinRM. Needs local administrator rights."
  type        = string
}

variable "iis_password" {
  description = "Password for iis_username."
  type        = string
  sensitive   = true
}

variable "iis_port" {
  description = "WinRM port. 0 lets the provider pick 5985, or 5986 when use_tls is true."
  type        = number
  default     = 0
}

variable "iis_use_tls" {
  description = "Connect to WinRM over HTTPS."
  type        = bool
  default     = false
}

variable "iis_insecure" {
  description = "Skip TLS certificate validation. Only for self-signed certificates in test environments."
  type        = bool
  default     = false
}

variable "name_prefix" {
  description = "Prefix for every site, application pool and host name created here."
  type        = string
  default     = "sample"
}

variable "physical_root" {
  description = "Directory on the remote host under which all content directories are created. Windows drive path, backslashes only."
  type        = string
  default     = "C:\\inetpub\\wwwroot"

  validation {
    condition     = can(regex("^[a-zA-Z]:\\\\", var.physical_root))
    error_message = "physical_root must be a Windows drive path such as C:\\inetpub\\wwwroot."
  }
}

variable "ftp_physical_root" {
  description = "Directory on the remote host under which the FTP site's content directory is created. Windows drive path, backslashes only."
  type        = string
  default     = "C:\\inetpub\\ftproot"

  validation {
    condition     = can(regex("^[a-zA-Z]:\\\\", var.ftp_physical_root))
    error_message = "ftp_physical_root must be a Windows drive path such as C:\\inetpub\\ftproot."
  }
}

variable "http_port" {
  description = "Port the portal site listens on."
  type        = number
  default     = 8090
}

variable "ftp_port" {
  description = "Port the FTP site listens on. FTP and HTTP sites cannot share a port."
  type        = number
  default     = 8121
}

variable "host_header" {
  description = "Host name clients use to reach the portal site."
  type        = string
  default     = "sample-portal.local"
}
