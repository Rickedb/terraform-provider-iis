# IIS provider

> **Unofficial provider.** Not affiliated with or endorsed by HashiCorp, Microsoft, or OpenTF. It is published to an [HCP Terraform](https://app.terraform.io) private registry rather than to the public one — see [Installing](#installing).

The IIS provider enables [Terraform](https://terraform.io/)/[OpenTF](https://opentofu.org/) to manage IIS resources.

Still IIS reached his end-of-life (EOL), there are still many applications that run under IIS and managing manually or even via DevOps is really messy, organizing it with Terraform will make it cleaner!

## How does it work?

The provider connects directly to the remote server over [WinRM](https://learn.microsoft.com/en-us/windows/win32/winrm/portal) using a native [Go WinRM client](https://github.com/masterzen/winrm), and executes PowerShell scripts on the remote host using the built-in `WebAdministration` module.

No local PowerShell installation (or any other Windows tooling) is required on the machine running Terraform — only network access to the remote server, so be sure to have the ports 5985/5986 allowed there.

### Why powershell?

There is an available API called [IIS.Administration](https://github.com/microsoft/IIS.Administration) developed by Microsoft to enable managing IIS and relies o HTTP calls.
However, I didn't want to install it on every server of the company and some CI/CD scripts were already available deploying applications.

## Installing

### From the HCP Terraform private registry

Releases are published to an [HCP Terraform](https://app.terraform.io) private registry. Authenticate the CLI once per machine:

```sh
terraform login app.terraform.io
```

Then reference the provider by its private registry address, replacing `your-org` with the organization it was published to:

```hcl
terraform {
  required_providers {
    iis = {
      source  = "app.terraform.io/your-org/iis"
      version = "~> 0.1"
    }
  }
}
```

Runs executed inside HCP Terraform workspaces in that same organization resolve it without the login step.

[RELEASING.md](RELEASING.md) covers the other side of this: setting up the organization, the signing key, and cutting a release.

### Building from source

Without access to that registry — or while working on the provider itself — build the binary and install it as a local filesystem mirror, which is the layout Terraform CLI checks before ever reaching out to a registry. `make install` does all of this in one step; the long form is:

1. **Build the binary** (from the repo root):

   ```sh
   go build -o terraform-provider-iis
   ```

   On Windows, either build directly from a Windows machine/PowerShell, or cross-compile from Linux:

   ```sh
   GOOS=windows GOARCH=amd64 go build -o terraform-provider-iis.exe
   ```

2. **Copy it into Terraform's local plugin directory**, following the `<hostname>/<namespace>/<type>/<version>/<os>_<arch>/` layout Terraform expects. Since the provider isn't hosted anywhere, any hostname/namespace works as long as it matches what you put in `required_providers` — this README uses `local/rickedb/iis`.

   Linux/macOS:

   ```sh
   version=0.1.0
   os_arch=$(go env GOOS)_$(go env GOARCH)
   mkdir -p ~/.terraform.d/plugins/local/rickedb/iis/${version}/${os_arch}
   cp terraform-provider-iis ~/.terraform.d/plugins/local/rickedb/iis/${version}/${os_arch}/terraform-provider-iis_v${version}
   ```

   Windows (PowerShell):

   ```powershell
   $version = "0.1.0"
   $osArch = "windows_amd64"
   $dest = "$env:APPDATA\terraform.d\plugins\local\rickedb\iis\$version\$osArch"
   New-Item -ItemType Directory -Force -Path $dest | Out-Null
   Copy-Item terraform-provider-iis.exe "$dest\terraform-provider-iis_v$version.exe"
   ```

3. **Reference it in your Terraform configuration**:

   ```hcl
   terraform {
     required_providers {
       iis = {
         source  = "local/rickedb/iis"
         version = "0.1.0"
       }
     }
   }
   ```

   Then run `terraform init` as usual — no registry access is required since the binary is already present locally.

> Tip: while actively developing the provider, it's often faster to skip the copy/version dance above and use a [`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers) entry in `~/.terraformrc` pointing straight at the directory containing your freshly-built binary. `terraform init` isn't needed in that mode, but every `plan`/`apply` will show a warning that overrides are in effect.

### Running on Linux

Once the binary is in place under `~/.terraform.d/plugins/...` (step 2 above), Terraform CLI on Linux picks it up automatically — no extra configuration needed:

```sh
terraform init
terraform plan
terraform apply
```

### Running via Docker

The official `hashicorp/terraform` image doesn't ship any providers either, so the same local filesystem mirror has to be made visible *inside* the container. Mount your host's plugin directory into the container's `$HOME/.terraform.d/plugins` (the image runs as `root`, so that's `/root/.terraform.d/plugins`), along with the directory containing your `.tf` files:

```sh
# Build a Linux binary and install it into the local mirror first (from the repo root):
GOOS=linux GOARCH=amd64 go build -o terraform-provider-iis
version=0.1.0
mkdir -p ~/.terraform.d/plugins/local/rickedb/iis/${version}/linux_amd64
cp terraform-provider-iis ~/.terraform.d/plugins/local/rickedb/iis/${version}/linux_amd64/terraform-provider-iis_v${version}

# Then run Terraform in a container, with the plugin mirror and your working
# directory both mounted as volumes:
docker run --rm -it \
  -v ~/.terraform.d/plugins:/root/.terraform.d/plugins \
  -v "$(pwd)":/workspace \
  -w /workspace \
  hashicorp/terraform:latest init

docker run --rm -it \
  -v ~/.terraform.d/plugins:/root/.terraform.d/plugins \
  -v "$(pwd)":/workspace \
  -w /workspace \
  hashicorp/terraform:latest apply
```

Since the provider connects to IIS over WinRM (not local execution), the container itself never needs Windows/PowerShell — it only needs network access to the WinRM port on the target IIS server.

## How to use

Reference documentation for every resource and data source lives in [`docs/`](docs/) — this is the registry documentation, generated from the schema by [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs), so it never drifts from the code. Regenerate it with `make docs` after changing a schema; CI fails when it is stale.

[`samples/`](samples/) holds runnable root modules for each resource with every attribute spelled out, and [`examples/`](examples/) holds the shorter snippets embedded into the docs.

## Testing

There are two kinds of tests in this repo:

- **Unit-ish/ad-hoc tests** — regular `go test ./...`, no external dependencies, safe to run anywhere.
- **End-to-end (e2e) acceptance tests** under [`test/`](test/) — these exercise the provider against a *real* IIS server over WinRM using the Terraform SDK's acceptance testing framework. They're gated behind the `e2e` build tag and the SDK's `TF_ACC` environment variable, so they never run as part of a normal `go build`/`go test ./...`.

Because the provider talks to IIS purely over WinRM (no local PowerShell/Windows dependency required), the e2e tests can be run from **either a Linux or a Windows machine** — only the target IIS server needs to be Windows.

### 1. Prepare a target IIS server

Run [`scripts/e2e-vm-setup.ps1`](scripts/e2e-vm-setup.ps1) **as Administrator on the Windows machine that will host IIS** (e.g. a disposable VM). It configures WinRM, opens the required firewall ports, and installs IIS plus the extra features the provider's resources exercise. This step is the same regardless of which OS you'll run the tests from.

```powershell
.\scripts\e2e-vm-setup.ps1
```

You'll also need a local administrator account on that machine and to know its hostname/IP — the tests authenticate over WinRM using those credentials.

### 2. Run the tests from Linux/macOS

```sh
cat > .env.e2e <<EOF
IIS_HOSTNAME=192.168.x.x
IIS_USERNAME=Administrator
IIS_PASSWORD=your-password-here
EOF

./scripts/run-e2e.sh
```

`scripts/run-e2e.sh` sources `.env.e2e` (gitignored), sets `TF_ACC=1`, and runs `go test -tags e2e ./test/... -v -timeout 30m`.

### 3. Run the tests from Windows

There's no `.sh`-compatible runner for native Windows shells, so set the environment variables directly and invoke `go test` yourself (PowerShell):

```powershell
$env:TF_ACC = "1"
$env:IIS_HOSTNAME = "192.168.x.x"
$env:IIS_USERNAME = "Administrator"
$env:IIS_PASSWORD = "your-password-here"

go test -tags e2e ./test/... -v -timeout 30m
```

(Running under WSL works the same as the Linux instructions above.)

### Optional environment variables

`IIS_PORT` (default 5985/5986), `IIS_USE_TLS` (default `false`), and `IIS_INSECURE` (skip TLS cert validation, default `false`) can also be set if your target server isn't using plain WinRM over HTTP on the default port.


