package main

import (
	"flag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
	iis "github.com/rickedb/terraform-provider-iis/iis"
)

// Run "go generate" to regenerate docs/ from the provider schema and the
// examples/ directory. tfplugindocs needs a terraform binary on PATH.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@v0.25.0 generate --provider-name iis

var (
	// version is stamped by GoReleaser at release time (see .goreleaser.yml).
	version = "dev"

	// providerAddress is the registry address of this provider. It is only
	// used when running with -debug, where Terraform has to be told which
	// provider the running process is standing in for, so it must match the
	// source in required_providers. Override it at build time for a registry
	// other than the default:
	//
	//	go build -ldflags "-X main.providerAddress=app.terraform.io/my-org/iis"
	providerAddress = "app.terraform.io/rickedb/iis"
)

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "run the provider in debug mode, for attaching a debugger such as delve")
	flag.Parse()

	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: iis.Provider,
		ProviderAddr: providerAddress,
		Debug:        debug,
	})
}
