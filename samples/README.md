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
| [ftp_site/](ftp_site/) | `iis_ftp_site` — anonymous read-only and authenticated writable FTP, FTPS, user isolation, authorization rules |
| [web_application/](web_application/) | `iis_web_application` — an application under a site, isolated in its own pool |
| [virtual_directory/](virtual_directory/) | `iis_virtual_directory` — on the site root and under an application, with impersonation |
| [authentication/](authentication/) | `iis_authentication` — anonymous, Windows and Basic, at the site root and per application |
| [http_redirect/](http_redirect/) | `iis_http_redirect` — a whole site redirect and a single moved path |
| [custom_header/](custom_header/) | `iis_custom_header` — one header, a `for_each` set of security headers, and a per-application header |
| [directory_browsing/](directory_browsing/) | `iis_directory_browsing` — off at the root, on for one virtual directory |
| [default_document/](default_document/) | The `default_document` block — an ordered list on a site root and on an application |
| [data_sources/](data_sources/) | The `iis_application_pool` and `iis_virtual_directory` data sources |
| [complete/](complete/) | Everything above in one deployment, driven by variables |

## Running a sample

The provider is not on any registry, so build it and install it as a local
filesystem mirror first — see [Installing](../README.md#installing) in the root
README. Every sample refers to it as `local/rickedb/iis` version `0.1.0`.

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
  created on the remote host, and the provider creates missing physical paths
  (granting `IIS_IUSRS` full control on new virtual directory paths). Use a
  host you are happy to throw away — `terraform destroy` when you are done.
- **Ports and host names.** Each sample binds a different port in the
  8080-8091 range so several can coexist; the host names are `*.local`
  placeholders. Point a `hosts` entry at the server, or just use the port with
  no host header where the sample provides one. The FTP sample binds
  8121/8122 instead, since FTP and HTTP sites cannot share a port.
- **Optional role features.** Windows/Basic authentication, HTTP redirection,
  directory browsing, default documents, failed request tracing and FTP
  publishing are separate IIS features. `scripts/e2e-vm-setup.ps1` installs
  all of them; each sample notes the `Install-WindowsFeature` it needs at the
  top.
- **Config-section writes are not concurrency safe.** `iis_authentication`,
  `iis_custom_header`, `iis_directory_browsing` and `iis_http_redirect` all
  edit the same `web.config` under the site's physical path. Terraform writes
  them in parallel, so if an apply fails on a config write, rerun it with
  `-parallelism=1`. The `default_document` block is not affected: it is written
  by the resource that owns the location.
- **Leftover `web.config`.** Destroying a site leaves its `web.config` behind
  on disk. Re-applying a sample over that file fails with "Cannot add
  duplicate collection entry" for `iis_custom_header` — delete the file first:

  ```sh
  go run ../../scripts/vmexec 'Remove-Item C:\inetpub\wwwroot\sample-portal\web.config -Force'
  ```

## Known gaps these samples work around

Behaviour of the provider as it stands, not of the samples:

- `iis_application_pool.state` is declared but never populated, so it always
  reads back empty.
- `iis_application_pool.process_model.password` is accepted but never written
  to IIS — a `SpecificUser` pool identity has to have its password set another
  way.
- The `iis_web_site` data source fails with `Invalid address to set:
  []string{"binding"}` because its schema is missing the `binding` attribute
  the read writes.
- The `iis_web_application` data source marks `web_site_name` computed, so
  there is no way to say which site to search.
- `iis_ftp_site` does not cover every part of an FTP site's `<ftpServer>`
  configuration yet. Log file settings, directory browsing flags, command
  filtering, data channel security, client certificate validation, custom
  authentication and authorization providers, and the `ActiveDirectory` and
  `Custom` user isolation modes are all left at whatever the host has — the
  resource neither reads nor writes them.
