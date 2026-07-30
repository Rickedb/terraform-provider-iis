package agent

import "strings"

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
