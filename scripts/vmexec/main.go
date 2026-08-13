// Command vmexec runs an arbitrary PowerShell script on the e2e IIS host over
// WinRM and prints its stdout, stderr and exit code. It exists purely for
// debugging: it is the quickest way to check what the remote host actually
// looks like before, during or after an e2e test run, without going through
// the provider.
//
// Connection details come from the same IIS_* environment variables the
// provider and the e2e tests use. If they are not already set, .env.e2e in the
// repo root is loaded automatically, so this works with no setup beyond what
// scripts/run-e2e.sh already needs:
//
//	go run ./scripts/vmexec 'Get-Website | Format-List name,state,physicalPath'
//
// Each argument is one line of the script, which keeps multi-statement
// one-liners readable:
//
//	go run ./scripts/vmexec \
//	    'Import-Module WebAdministration' \
//	    'Get-ChildItem IIS:\AppPools | Select-Object name,state'
//
// Longer scripts can come from a file or stdin instead:
//
//	go run ./scripts/vmexec -f ./scratch/debug.ps1
//	go run ./scripts/vmexec - <<'PS'
//	Get-WebConfiguration //system.webServer/httpProtocol -PSPath 'IIS:\Sites\example'
//	PS
//
// Unlike agent.Client.Execute, this never turns a non-empty stderr into an
// error: stdout and stderr are always both printed, and the process exits with
// the remote exit code, so partial output stays visible when a script fails.
package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/masterzen/winrm"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "vmexec: %v\n", err)
		os.Exit(1)
	}
}

type options struct {
	scriptFile string
	envFile    string
	timeout    time.Duration
	raw        bool
}

func run() error {
	var opts options
	flag.StringVar(&opts.scriptFile, "f", "", "read the script from this file instead of the arguments")
	flag.StringVar(&opts.envFile, "env", "", "env file to load (default: .env.e2e in the repo root, if present)")
	flag.DurationVar(&opts.timeout, "timeout", 5*time.Minute, "give up if the remote script has not finished by then")
	flag.BoolVar(&opts.raw, "raw", false, "send the script as-is over stdin instead of wrapping it in a base64 script block")
	flag.Usage = usage
	flag.Parse()

	script, err := readScript(opts.scriptFile, flag.Args())
	if err != nil {
		return err
	}
	if strings.TrimSpace(script) == "" {
		flag.Usage()
		return fmt.Errorf("no script given")
	}

	if err := loadEnvFile(opts.envFile); err != nil {
		return err
	}

	client, endpoint, err := newClient()
	if err != nil {
		return err
	}

	payload := psPayload(script)
	if opts.raw {
		payload = script
	}

	ctx, cancel := context.WithTimeout(context.Background(), opts.timeout)
	defer cancel()

	fmt.Fprintf(os.Stderr, "vmexec: running %d line(s) on %s\n", strings.Count(strings.TrimRight(script, "\n"), "\n")+1, endpoint)

	stdout, stderr, exitCode, err := client.RunWithContextWithString(ctx, psShell, payload)
	// stdout/stderr are still worth printing when err is non-nil: the remote
	// shell may have produced output before the transport gave up.
	if stdout != "" {
		fmt.Fprint(os.Stdout, ensureTrailingNewline(stdout))
	}
	if stderr != "" {
		fmt.Fprint(os.Stderr, ensureTrailingNewline(stderr))
	}
	if err != nil {
		return fmt.Errorf("failed to execute remote script: %w", err)
	}

	if exitCode != 0 {
		fmt.Fprintf(os.Stderr, "vmexec: remote script exited with code %d\n", exitCode)
		os.Exit(exitCode)
	}
	return nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage: go run ./scripts/vmexec [flags] [script line]...

Runs a PowerShell script on the IIS host described by IIS_HOSTNAME,
IIS_USERNAME, IIS_PASSWORD (and optionally IIS_PORT, IIS_USE_TLS,
IIS_INSECURE), falling back to .env.e2e in the repo root for any that are
unset. Use "-f <file>" to read the script from a file, or "-" as the only
argument to read it from stdin.

Flags:
`)
	flag.PrintDefaults()
}

// readScript resolves the script text from -f, the positional arguments, or
// stdin. Positional arguments are joined with newlines so that each one is a
// separate statement.
func readScript(scriptFile string, args []string) (string, error) {
	if scriptFile != "" {
		if len(args) > 0 {
			return "", fmt.Errorf("-f and positional script arguments are mutually exclusive")
		}
		contents, err := os.ReadFile(scriptFile)
		if err != nil {
			return "", fmt.Errorf("failed to read script file: %w", err)
		}
		return string(contents), nil
	}

	if len(args) == 1 && args[0] == "-" {
		contents, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("failed to read script from stdin: %w", err)
		}
		return string(contents), nil
	}

	return strings.Join(args, "\n"), nil
}

func newClient() (*winrm.Client, string, error) {
	hostname := os.Getenv("IIS_HOSTNAME")
	username := os.Getenv("IIS_USERNAME")
	password := os.Getenv("IIS_PASSWORD")
	if hostname == "" || username == "" || password == "" {
		return nil, "", fmt.Errorf("IIS_HOSTNAME, IIS_USERNAME and IIS_PASSWORD must be set (directly or via .env.e2e)")
	}

	useTLS := parseBoolEnv("IIS_USE_TLS")
	insecure := parseBoolEnv("IIS_INSECURE")

	port, err := parseIntEnv("IIS_PORT")
	if err != nil {
		return nil, "", fmt.Errorf("invalid IIS_PORT: %w", err)
	}
	if port == 0 {
		port = 5985
		if useTLS {
			port = 5986
		}
	}

	endpoint := winrm.NewEndpoint(hostname, port, useTLS, insecure, nil, nil, nil, 0)

	params := *winrm.DefaultParameters
	// Negotiate/NTLM, matching agent.Client so that anything reproduced here
	// authenticates exactly the way the provider does.
	params.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }

	client, err := winrm.NewClientWithParameters(endpoint, username, password, &params)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create WinRM client: %w", err)
	}

	return client, fmt.Sprintf("%s@%s:%d", username, hostname, port), nil
}

// psShell and psPayload mirror iis/agent/client.go, deliberately duplicated
// rather than exported from the agent package: this tool has to be able to
// send a script the way the provider does *and*, via -raw, the ways it does
// not, which is the whole point of having it. See the comments on
// agent.psPayload for why the script is base64-encoded into a script block.
const psShell = "powershell.exe -NoProfile -NonInteractive -NoLogo -Command -"

func psPayload(script string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(script))
	return fmt.Sprintf(
		"$ProgressPreference = 'SilentlyContinue';$script=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('%s')); & ([ScriptBlock]::Create($script))\n",
		encoded)
}

// loadEnvFile populates any IIS_* variables that are not already set from an
// env file, so this tool needs no more setup than scripts/run-e2e.sh. An
// explicitly requested file that is missing is an error; the default one being
// missing is not, since the variables may already be exported.
func loadEnvFile(path string) error {
	explicit := path != ""
	if !explicit {
		root, err := repoRoot()
		if err != nil {
			return nil
		}
		path = filepath.Join(root, ".env.e2e")
	}

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) && !explicit {
			return nil
		}
		return fmt.Errorf("failed to read env file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := parseEnvLine(scanner.Text())
		if !ok {
			continue
		}
		if _, set := os.LookupEnv(key); set {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// parseEnvLine handles the KEY=VALUE lines .env.e2e is documented to contain,
// skipping comments and blanks. It is intentionally not a full shell parser -
// the file is sourced by run-e2e.sh, so anything fancier belongs there.
func parseEnvLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")

	key, value, ok = strings.Cut(line, "=")
	if !ok {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	return key, value, key != ""
}

// repoRoot walks up from the working directory looking for go.mod, so the tool
// finds .env.e2e regardless of which subdirectory it is invoked from.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %q", dir)
		}
		dir = parent
	}
}

func parseIntEnv(key string) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}

func parseBoolEnv(key string) bool {
	parsed, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return false
	}
	return parsed
}

func ensureTrailingNewline(s string) string {
	if strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}
