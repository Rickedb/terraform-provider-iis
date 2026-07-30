package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func (client Client) newWinRMClient() (*winrm.Client, error) {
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

	endpoint := winrm.NewEndpoint(hostname, port, client.UseTLS, client.Insecure, nil, nil, nil, 0)

	params := *winrm.DefaultParameters
	// Negotiate/NTLM authentication, equivalent to the previous
	// "-Authentication Negotiate" behavior used for local accounts.
	params.TransportDecorator = func() winrm.Transporter { return &winrm.ClientNTLM{} }

	return winrm.NewClientWithParameters(endpoint, client.Username, client.Password, &params)
}

// Execute runs the given PowerShell script on the remote host over WinRM and
// returns its stdout. The script is transported as a base64-encoded command,
// so callers are still responsible for using psQuote() when interpolating
// any user-supplied values into the script text.
func (client Client) Execute(script string) (*[]byte, error) {
	winrmClient, err := client.newWinRMClient()
	if err != nil {
		return nil, fmt.Errorf("failed to create WinRM client: %w", err)
	}

	stdout, stderr, exitCode, err := winrmClient.RunPSWithContextWithString(context.Background(), script, "")
	if err != nil {
		return nil, fmt.Errorf("failed to execute remote script: %w", err)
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
