package agent

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/masterzen/winrm"
)

// Client holds the connection details used to reach the remote IIS host over
// WinRM. No local PowerShell installation is required: scripts are sent to
// the remote host directly over the WinRM protocol.
type Client struct {
	Hostname string
	Username string
	Password string
	Port     int
	UseTLS   bool
	Insecure bool
}

// hostPort resolves the host and port to connect to, applying the documented
// defaults for each.
func (client Client) hostPort() (string, int) {
	hostname := client.Hostname
	if hostname == "" {
		hostname = "localhost"
	}

	port := client.Port
	if port == 0 {
		port = 5985
		if client.UseTLS {
			port = 5986
		}
	}

	return hostname, port
}

func (client Client) newWinRMClient() (*winrm.Client, error) {
	hostname, port := client.hostPort()
	endpoint := winrm.NewEndpoint(hostname, port, client.UseTLS, client.Insecure, nil, nil, nil, 0)

	params := *winrm.DefaultParameters
	// Negotiate/NTLM authentication, equivalent to the previous
	// "-Authentication Negotiate" behavior used for local accounts.
	params.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }

	return winrm.NewClientWithParameters(endpoint, client.Username, client.Password, &params)
}

// psShell reads the script to run from stdin rather than taking it as a
// command-line argument. WinRM's RunPS* helpers pass the script as
// "powershell.exe -EncodedCommand <base64>", which inflates it roughly 2.7x
// (UTF-16LE, then base64) and trips Windows' 8191-character command line
// limit well before the scripts this provider generates are exhausted -
// updateAppPool alone encodes to ~9.5k characters. Feeding stdin has no such
// limit.
const psShell = "powershell.exe -NoProfile -NonInteractive -NoLogo -Command -"

// psPreamble is what winrm.Powershell() prepends when it builds an encoded
// command; it suppresses progress bars, which PowerShell writes to stderr and
// which would otherwise be mistaken for errors below.
const psPreamble = "$ProgressPreference = 'SilentlyContinue';"

// psPayload wraps the script in a base64-encoded script block that the remote
// shell decodes and invokes as a single unit.
//
// "powershell.exe -Command -" does not read stdin as a script: it reads it the
// way the interactive console does, one statement per line. A statement that
// spans several lines - the "if (!(Test-Path $path)) { ... }" block every
// site, application and virtual directory script opens with - is never
// completed, and the shell then discards the *entire* input, silently: no
// output, nothing on stderr, exit code 0. Every Set-ItemProperty that followed
// the block simply never ran, which is indistinguishable from a script that
// ran and did nothing.
//
// Handing the shell one line that reconstructs the script and invokes it as a
// script block sidesteps the line-at-a-time parsing entirely, and base64
// keeps the script's own quotes and newlines out of that line. The encoding
// only has to survive a single line of stdin, so it is not subject to the
// command-line length limit that rules out -EncodedCommand.
func psPayload(script string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(script))
	return fmt.Sprintf(
		"%s$script=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('%s')); & ([ScriptBlock]::Create($script))\n",
		psPreamble, encoded)
}

// WinRM intermittently answers a perfectly valid NTLM handshake with a 401,
// most often when operations run close together. Retrying is safe: a 401 is
// returned before the remote shell is created, so the script cannot have run
// and cannot have partially applied.
//
// Transport failures are deliberately NOT retried by Execute. A reset can
// arrive after the remote command already ran, and replaying a non-idempotent
// script (say Add-WebConfigurationProperty) would duplicate configuration.
// ExecuteQuery does retry them, because a read-only script can be replayed
// whether or not it already ran.
const (
	executeAttempts = 3
	executeBackoff  = 300 * time.Millisecond
)

// Execute runs the given PowerShell script on the remote host over WinRM and
// returns its stdout. The script is piped to the remote powershell.exe over
// stdin, so callers are still responsible for using psQuote() when
// interpolating any user-supplied values into the script text.
func (client Client) Execute(script string) (*[]byte, error) {
	var stdout *[]byte
	var err error

	for attempt := 1; ; attempt++ {
		stdout, err = client.execute(script)
		if err == nil {
			return stdout, nil
		}
		if attempt == executeAttempts || !isAuthFailure(err) {
			break
		}
		time.Sleep(time.Duration(attempt) * executeBackoff)
	}

	if isAuthFailure(err) {
		// The underlying "401 - invalid content type" is the winrm library
		// failing to parse an empty error body as SOAP; on its own it tells
		// the user nothing about what actually went wrong.
		hostname, port := client.hostPort()
		return nil, fmt.Errorf("WinRM rejected the credentials for %s@%s:%d after %d attempts "+
			"(check the username and password, and whether the account is locked out): %w",
			client.Username, hostname, port, executeAttempts, err)
	}

	return nil, err
}

// isAuthFailure reports whether err is a WinRM 401. The winrm library has no
// typed error for HTTP status codes, so this has to match on the message.
func isAuthFailure(err error) bool {
	return err != nil && strings.Contains(err.Error(), "http response error: 401")
}

// transportError marks a failure to reach the remote shell, as opposed to a
// script that ran and reported an error of its own. The distinction is what
// decides whether replaying the script is meaningful.
type transportError struct {
	err error
}

func (e *transportError) Error() string { return e.err.Error() }
func (e *transportError) Unwrap() error { return e.err }

// isRetryableQueryFailure reports whether err is worth replaying for a
// read-only script: a transport fault that may have swallowed the response,
// but not a rejected credential (replaying that only burns login attempts
// against an account the error itself warns may lock out) and not a script
// that ran and failed on its own terms.
func isRetryableQueryFailure(err error) bool {
	var transport *transportError
	return errors.As(err, &transport) && !isAuthFailure(err)
}

// psSentinel is echoed as the final statement of every query script so that a
// response the remote shell never produced can be told apart from one that
// legitimately matched nothing.
//
// The same WinRM flakiness that usually shows up as a 401 or a connection
// reset occasionally reports success instead: exit code 0, empty stdout and
// empty stderr, after a stall of ~19s, when the script cannot have run. Every
// caller here reads an empty response as "the object does not exist", so
// without a sentinel a dropped connection is indistinguishable from a missing
// object - which turns into a spurious "could not be found at the host" on
// create, and would make Terraform drop a live resource from state on read.
const psSentinel = "@@iis-provider-end-of-output@@"

// ExecuteQuery runs a read-only script and returns its output with the
// sentinel stripped. Unlike Execute it retries a response that arrives without
// the sentinel: queries have no side effects, so replaying one is safe.
func (client Client) ExecuteQuery(script string) (*[]byte, error) {
	// The sentinel goes on its own line after the script so that it is the
	// last thing the script block writes to stdout.
	sentinelScript := fmt.Sprintf("%s\n'%s'\n", script, psSentinel)

	for attempt := 1; ; attempt++ {
		stdout, err := client.Execute(sentinelScript)

		switch {
		case err == nil:
			output := string(*stdout)
			if index := strings.LastIndex(output, psSentinel); index >= 0 {
				trimmed := []byte(strings.TrimSpace(output[:index]))
				return &trimmed, nil
			}
			// Success with no sentinel means the shell never ran the script.
			err = errors.New("remote script reported success but produced no output, so it cannot have run")
		case !isRetryableQueryFailure(err):
			// A script that ran and failed on its own terms, or a credential
			// the host rejected: replaying it would not change the answer.
			return nil, err
		}

		if attempt == executeAttempts {
			return nil, fmt.Errorf("querying the host failed after %d attempts (WinRM here drops responses "+
				"intermittently); script: %s: %w", executeAttempts, strings.TrimSpace(script), err)
		}
		time.Sleep(time.Duration(attempt) * executeBackoff)
	}
}

func (client Client) execute(script string) (*[]byte, error) {
	winrmClient, err := client.newWinRMClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create WinRM client: %w", err)
	}

	stdout, stderr, exitCode, err := winrmClient.RunWithContextWithString(context.Background(), psShell, psPayload(script))
	if err != nil {
		return nil, &transportError{fmt.Errorf("failed to execute remote script: %w", err)}
	}

	stderr = strings.TrimSpace(stderr)
	if exitCode != 0 || stderr != "" {
		if stderr == "" {
			stderr = fmt.Sprintf("remote script exited with code %d", exitCode)
		}
		return nil, errors.New(stderr)
	}

	bytes := []byte(stdout)
	return &bytes, nil
}
