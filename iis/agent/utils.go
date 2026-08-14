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
