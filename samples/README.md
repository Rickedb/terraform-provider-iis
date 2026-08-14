# Samples

Runnable Terraform configurations for every resource in this provider. Each
directory is a standalone root module: it declares the provider, creates
whatever it depends on (an application pool, a site, an application) and then
shows the resource itself with **every** attribute spelled out, defaults
included, so the files double as a reference.

| Directory | Shows |
| --- | --- |
| [application_pool/](application_pool/) | `iis_application_pool` — process model, recycling, CPU limits, rapid-fail protection, and a pool running as a specific user |
| [web_site/](web_site/) | `iis_web_site` — multiple bindings, HTTPS/SNI, failed request tracing, HSTS |
| [ftp_site/](ftp_site/) | `iis_ftp_site` — an FTP site and its bindings |
| [web_application/](web_application/) | `iis_web_application` — an application under a site, isolated in its own pool |
| [data_sources/](data_sources/) | The `iis_application_pool`, `iis_web_site` and `iis_web_application` data sources |
| [complete/](complete/) | Everything above in one deployment, driven by variables |

## Running a sample

Every sample refers to the provider as `local/rickedb/iis` version `0.1.0`, so
build it and install it as a local filesystem mirror first — `make install`
from the repo root, or see [Installing](../README.md#installing). To run them
against the published provider instead, swap the `source` in each
`required_providers` block for `app.terraform.io/<your-org>/iis`.

Connection settings come from the environment, so nothing has to be edited to
point a sample at a host:

```sh
export IIS_HOSTNAME=192.168.x.x
export IIS_USERNAME=Administrator
export IIS_PASSWORD=your-password-here
# optional: IIS_PORT, IIS_USE_TLS, IIS_INSECURE

cd samples/web_site
terraform init
terraform plan
terraform apply
```

Each sample's `provider "iis"` block lists the same settings commented out, for
setting them inline instead. The [complete/](complete/) sample takes them as
variables — copy
[terraform.tfvars.example](complete/terraform.tfvars.example) to
`terraform.tfvars` and fill it in.

While developing the provider itself, a
[`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers)
entry pointing at the freshly built binary skips the install step, and
`terraform init` with it.

## Before you apply

- **These create real objects.** Sites, pools and content directories are
  created on the remote host, and the provider creates missing physical paths.
  Use a host you are happy to throw away — `terraform destroy` when you are
  done.
- **Ports and host names.** Each sample binds a different port in the
  8080-8091 range so several can coexist; the host names are `*.local`
  placeholders. Point a `hosts` entry at the server, or just use the port with
  no host header where the sample provides one. The FTP sample binds
  8121/8122 instead, since FTP and HTTP sites cannot share a port.
- **Optional role features.** Failed request tracing and FTP publishing are
  separate IIS features. `scripts/e2e-vm-setup.ps1` installs them; each sample
  notes the `Install-WindowsFeature` it needs at the top.

## Known gaps these samples work around

Behaviour of the provider as it stands, not of the samples:

- `iis_application_pool.state` is declared but never populated, so it always
  reads back empty.
- `iis_application_pool.process_model.password` is accepted but never written
  to IIS — a `SpecificUser` pool identity has to have its password set another
  way.
- `iis_ftp_site` manages the site and its bindings only. The rest of the
  `<ftpServer>` configuration — SSL policy, authentication, authorization
  rules, user isolation, connection limits, messages, file handling and
  firewall support — is neither read nor written, so a new FTP site keeps
  whatever IIS defaults to. IIS defaults to requiring SSL on both channels and
  to authorizing nobody, so such a site is not reachable until those are
  configured out of band.
