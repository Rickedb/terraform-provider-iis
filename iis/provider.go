package iis

import (
	"context"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// envDefaultInt is like schema.EnvDefaultFunc but parses the environment
// variable as an int, since EnvDefaultFunc always returns a raw string which
// is incompatible with TypeInt fields.
func envDefaultInt(key string, defaultValue int) schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		if v := os.Getenv(key); v != "" {
			return strconv.Atoi(v)
		}
		return defaultValue, nil
	}
}

// envDefaultBool is like schema.EnvDefaultFunc but parses the environment
// variable as a bool, since EnvDefaultFunc always returns a raw string which
// is incompatible with TypeBool fields.
func envDefaultBool(key string, defaultValue bool) schema.SchemaDefaultFunc {
	return func() (interface{}, error) {
		if v := os.Getenv(key); v != "" {
			return strconv.ParseBool(v)
		}
		return defaultValue, nil
	}
}

func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"hostname": {
				Description: "The remote server which will be hosting the resources. Defaults to 'localhost' when not set",
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("IIS_HOSTNAME", "localhost"),
			},
			"port": {
				Description: "The WinRM port to connect to on the remote server. Defaults to 5985, or 5986 when 'use_tls' is enabled",
				Type:        schema.TypeInt,
				Optional:    true,
				DefaultFunc: envDefaultInt("IIS_PORT", 0),
			},
			"use_tls": {
				Description: "Whether to connect to WinRM over HTTPS",
				Type:        schema.TypeBool,
				Optional:    true,
				DefaultFunc: envDefaultBool("IIS_USE_TLS", false),
			},
			"insecure": {
				Description: "Skip TLS certificate validation when 'use_tls' is enabled. Only use this for testing against self-signed certificates",
				Type:        schema.TypeBool,
				Optional:    true,
				DefaultFunc: envDefaultBool("IIS_INSECURE", false),
			},
			"username": {
				Description: "The username to be used at credentials when accessing the remote server (it must have administrator permissions)",
				Type:        schema.TypeString,
				Optional:    true,
				DefaultFunc: schema.EnvDefaultFunc("IIS_USERNAME", ""),
			},
			"password": {
				Description: "The password to be used at credentials when accessing the remote server",
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				DefaultFunc: schema.EnvDefaultFunc("IIS_PASSWORD", ""),
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"iis_application_pool":   resourceApplicationPool(),
			"iis_web_site":           resourceWebsite(),
			"iis_ftp_site":           resourceFtpSite(),
			"iis_web_application":    resourceWebApplication(),
			"iis_virtual_directory":  resourceVirtualDirectory(),
			"iis_authentication":     resourceAuthentication(),
			"iis_http_redirect":      resourceHttpRedirect(),
			"iis_custom_header":      resourceCustomHeader(),
			"iis_directory_browsing": resourceDirectoryBrowsing(),
		},
		DataSourcesMap: map[string]*schema.Resource{
			"iis_application_pool":  dataSourceApplicationPool(),
			"iis_web_site":          dataSourceWebSite(),
			"iis_ftp_site":          dataSourceFtpSite(),
			"iis_web_application":   dataSourceWebApplication(),
			"iis_virtual_directory": dataSourceVirtualDirectory(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	client := &agent.Client{
		Hostname: d.Get("hostname").(string),
		Username: d.Get("username").(string),
		Password: d.Get("password").(string),
		Port:     d.Get("port").(int),
		UseTLS:   d.Get("use_tls").(bool),
		Insecure: d.Get("insecure").(bool),
	}

	return client, nil
}
