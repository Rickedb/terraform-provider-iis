# terraform-provider-iis

A Terraform provider that manages IIS on a remote Windows host over WinRM. All
remote work goes through `agent.Client.Execute` in
[iis/agent/client.go](iis/agent/client.go), which pipes a PowerShell script to
the remote `powershell.exe` over stdin.

## Running commands against the IIS VM

There is a live IIS test host reachable over WinRM. **Use
[scripts/vmexec](scripts/vmexec/main.go) to run any PowerShell against it** —
to inspect state before/after a test, to reproduce a failing script by hand, or
to check what a resource actually wrote to IIS. Prefer it over guessing at what
the remote host looks like.

```sh
go run ./scripts/vmexec 'Get-Website | Format-List name,state,physicalPath'
go run ./scripts/vmexec 'Import-Module WebAdministration' 'Get-ChildItem IIS:\AppPools'
go run ./scripts/vmexec -f ./some-script.ps1
go run ./scripts/vmexec - < script.ps1
```

- Each positional argument is one line of the script.
- Credentials are read from `IIS_HOSTNAME` / `IIS_USERNAME` / `IIS_PASSWORD`
  (plus optional `IIS_PORT`, `IIS_USE_TLS`, `IIS_INSECURE`), falling back to
  `.env.e2e` in the repo root. No setup or sourcing needed, from any directory.
- It uses the same NTLM transport and the same base64-scriptblock payload as
  the provider, so its behavior matches `agent.Client`. `-raw` skips that
  wrapper when the wrapper itself is what's being debugged.
- stdout and stderr are always both printed and the process exits with the
  remote exit code — unlike `agent.Client.Execute`, which turns any stderr into
  an error and discards stdout.
- WinRM here intermittently answers with a 401 or resets the connection. That
  is known and documented in [iis/agent/client.go](iis/agent/client.go); just
  rerun. Do not conclude a script is broken from a single transport failure.

## Tests

- `go test ./...` — safe anywhere, no external dependencies.
- `./scripts/run-e2e.sh` — e2e acceptance tests in [test/](test/) against the
  real IIS host. Gated behind the `e2e` build tag and `TF_ACC`, and sources
  `.env.e2e`. These create and destroy real sites/app pools on the VM.

> Due to how slow is to await for e2e tests, do not run any e2e tests during prompt except when explicitly asked for
