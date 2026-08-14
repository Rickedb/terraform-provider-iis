# The FTP publishing service has to be installed on the host first:
#   Install-WindowsFeature Web-Ftp-Server, Web-Ftp-Service, Web-Ftp-Ext
#
# FTP sites live in the same IIS:\Sites collection as web sites, so an FTP site
# and a web site cannot share a name. They need no application pool.
resource "iis_ftp_site" "example" {
  name          = "example-ftp"
  physical_path = "C:\\inetpub\\ftproot\\example-ftp"

  server_auto_start = true
  allow_utf8        = true

  binding {
    ip          = "*"
    port        = 21
    host_header = ""
  }
}
