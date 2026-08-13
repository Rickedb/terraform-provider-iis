//go:build e2e

package test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// parseIntEnv parses the given environment variable as an int, returning 0
// if it is unset or invalid.
func parseIntEnv(key string) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return 0, nil
	}
	return strconv.Atoi(v)
}

// parseBoolEnv parses the given environment variable as a bool, returning
// false if it is unset or invalid.
func parseBoolEnv(key string) bool {
	v := os.Getenv(key)
	if v == "" {
		return false
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return false
	}
	return parsed
}

// testAccResetSite removes whatever an earlier run left behind for the given
// site, so that each run starts from a known state instead of inheriting the
// wreckage of the last failure. It is meant for PreCheck, and only ever for
// names the tests themselves own.
//
// Two kinds of leftovers accumulate. A run whose destroy did not complete
// leaves the site and its application pool on the host, and the next run's
// New-Website fails with "target element already exists". And IIS keeps the
// per-site settings these tests exercise - default documents, custom headers,
// authentication, HTTP redirects, directory browsing - in a web.config inside
// the site's physical root rather than in applicationHost.config, which
// Remove-Website does not touch; the collection sections have a unique key
// attribute, so re-adding an entry that is still on disk fails with "Cannot
// add duplicate collection entry", while the single-element sections quietly
// start from the previous run's values instead of IIS defaults.
//
// An application or virtual directory keeps its own settings in a web.config
// under its own root, so any such path is passed as an extra path to clear.
func testAccResetSite(t *testing.T, siteName string, poolName string, physicalPath string, extraPaths ...string) {
	t.Helper()

	var configs strings.Builder
	for _, path := range append([]string{physicalPath}, extraPaths...) {
		configs.WriteString(fmt.Sprintf(`
			$config = Join-Path %s 'web.config';
			if (Test-Path $config) { Remove-Item $config -Force };
		`, psQuote(path)))
	}

	script := fmt.Sprintf(`
		Import-Module WebAdministration;
		if (Test-Path ('IIS:\Sites\' + %[1]s)) { Remove-Website -Name %[1]s };
		if (Test-Path ('IIS:\AppPools\' + %[2]s)) { Remove-WebAppPool -Name %[2]s };
		%[3]s
	`, psQuote(siteName), psQuote(poolName), configs.String())

	// agent.Client only retries WinRM 401s: a reset can arrive after the
	// script already ran, and replaying a non-idempotent one would duplicate
	// configuration. Removing things only if they are present is idempotent,
	// so this helper can retry the resets too rather than failing the run for
	// a transport hiccup that has nothing to do with what is under test.
	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		if _, err = testAccClient().Execute(script); err == nil {
			return
		}
		time.Sleep(time.Duration(attempt) * 300 * time.Millisecond)
	}

	t.Fatalf("failed to reset leftover state for site %s: %s", siteName, err)
}

// psQuote mirrors the provider's own PowerShell string quoting for values
// these helpers interpolate into scripts.
func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
