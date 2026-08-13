package agent

import (
	"fmt"
	"strings"
)

// ensurePhysicalPathScript creates the given content directory if it is not
// there yet, and leaves it in $path for the rest of the script to refer to.
//
// IIS does not create the directory a site points at, and a site whose content
// directory does not exist answers every request with a 500, so every resource
// that owns a physical path opens with this.
func ensurePhysicalPathScript(physicalPath string) string {
	return fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
			New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
		}
	`, psQuote(physicalPath))
}

// sitePhysicalPathScript reads the content directory of the site at the given
// IIS path into $path, for the rest of the script to refer to. A site that is
// not there leaves $path empty rather than failing.
//
// IIS stores the path as it was written, so a site can point at
// "%SystemDrive%\inetpub\wwwroot"; the variables are expanded here, since
// nothing further down would match a path spelled that way.
func sitePhysicalPathScript(psPath string) string {
	return fmt.Sprintf(`
		$path = '';
		$site = Get-Item %s -ErrorAction SilentlyContinue;
		if ($null -ne $site) { $path = [System.Environment]::ExpandEnvironmentVariables([string]$site.physicalPath) };
	`, psQuote(psPath))
}

// removePhysicalPathScript deletes the content directory sitePhysicalPathScript
// left in $path. It is the counterpart of ensurePhysicalPathScript, and belongs
// after the site pointing at the directory is gone: while the site is still
// there IIS holds handles inside it.
//
// Two things are never deleted, because they are not the site's to delete: a
// directory another site still points at, and a root - a bare drive such as
// "C:\" or the root of a UNC share, which a site should not be pointing at in
// the first place but which would take everything on the volume or share with
// it if one did.
//
// A directory that will not go is left where it is rather than failed on. The
// site is already gone by this point, so failing here would fail a destroy
// that has in fact done its job, and Terraform would then be holding a
// resource whose site no longer exists to remove on the next run.
func removePhysicalPathScript() string {
	return `
		if ($path -ne '' -and (Test-Path -LiteralPath $path)) {
			$root = $path.TrimEnd('\');
			$isRoot = $root -match '^[a-zA-Z]:$' -or $root -match '^\\\\[^\\]+\\[^\\]+$';
			$shared = @(Get-Website | Where-Object {
				[System.Environment]::ExpandEnvironmentVariables([string]$_.physicalPath).TrimEnd('\') -eq $root
			}).Count -gt 0;

			if (-not $isRoot -and -not $shared) {
				Remove-Item -LiteralPath $path -Recurse -Force -ErrorAction SilentlyContinue;
				if (Test-Path -LiteralPath $path) {
					Start-Sleep -Milliseconds 500;
					Remove-Item -LiteralPath $path -Recurse -Force -ErrorAction SilentlyContinue;
				}
			}
		}
	`
}

func toPascalCase(value bool) string {
	bVal := "False"
	if value {
		bVal = "True"
	}

	return bVal
}

// psQuote returns a single-quoted PowerShell string literal for the given
// value, escaping any embedded single quotes by doubling them (the standard
// PowerShell escaping rule). Always use this instead of interpolating raw
// user-supplied strings directly into PowerShell script text, to avoid
// script injection.
func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
