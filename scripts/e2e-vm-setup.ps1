<#
.SYNOPSIS
    Bootstraps a Windows Server VM (e.g. a GNOME Boxes VM) so it can be used
    as an e2e test target for terraform-provider-iis over WinRM.

.DESCRIPTION
    Run this script as Administrator, once, inside the Windows VM. It:
      - Enables and configures WinRM for NTLM authentication over HTTP.
      - Opens the firewall for WinRM and for the ports used by the
        acceptance tests (7272/7273/7271 by default, plus 7290-7299 for
        the FTP site tests).
      - Installs IIS along with the management tools and the extra
        features exercised by the provider's resources (Basic/Windows
        auth, HTTP redirect, custom headers, directory browsing, default
        document, FTP publishing).

    This script does NOT create a user account or configure a static IP.
    You are expected to have already provisioned a local administrator
    account and to know the VM's IP/hostname before running the e2e tests.

.NOTES
    Intended for a private, throwaway test VM only. WinRM is configured
    over HTTP with NTLM (no HTTPS listener) for simplicity - do not expose
    this VM to an untrusted network.
#>

#Requires -RunAsAdministrator

$ErrorActionPreference = "Stop"

Write-Host "Configuring WinRM..."
winrm quickconfig -quiet

# Ensure basic/negotiate auth is enabled for NTLM-based WinRM clients.
winrm set winrm/config/service/auth '@{Basic="true"}'
winrm set winrm/config/service '@{AllowUnencrypted="true"}'
winrm set winrm/config/client/auth '@{Basic="true"}'

Write-Host "Opening firewall for WinRM (5985/5986)..."
New-NetFirewallRule -DisplayName "WinRM HTTP" -Direction Inbound -Protocol TCP -LocalPort 5985 -Action Allow -ErrorAction SilentlyContinue | Out-Null
New-NetFirewallRule -DisplayName "WinRM HTTPS" -Direction Inbound -Protocol TCP -LocalPort 5986 -Action Allow -ErrorAction SilentlyContinue | Out-Null

Write-Host "Opening firewall for e2e test HTTP ports..."
foreach ($port in 7271, 7272, 7273) {
    New-NetFirewallRule -DisplayName "IIS e2e test port $port" -Direction Inbound -Protocol TCP -LocalPort $port -Action Allow -ErrorAction SilentlyContinue | Out-Null
}

Write-Host "Opening firewall for e2e test FTP ports..."
foreach ($port in 7290..7299) {
    New-NetFirewallRule -DisplayName "IIS e2e test FTP port $port" -Direction Inbound -Protocol TCP -LocalPort $port -Action Allow -ErrorAction SilentlyContinue | Out-Null
}

Write-Host "Installing IIS and required features..."
Install-WindowsFeature -Name Web-Server, Web-Mgmt-Tools, Web-Mgmt-Console, `
    Web-Basic-Auth, Web-Windows-Auth, Web-Http-Redirect, `
    Web-Dir-Browsing, Web-Default-Doc, Web-Http-Errors, Web-Static-Content, `
    Web-Ftp-Server, Web-Ftp-Service, Web-Ftp-Ext

Write-Host ""
Write-Host "Done. Verify WinRM is reachable from your Linux host with:"
Write-Host "    winrm identify -r:http://<vm-ip>:5985 -auth:ntlm -u:<username> -p:<password>"
Write-Host "Then set IIS_HOSTNAME/IIS_USERNAME/IIS_PASSWORD accordingly (see scripts/run-e2e.sh)."
