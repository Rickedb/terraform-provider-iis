package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceWebsite() *schema.Resource {
	return &schema.Resource{
		Description:   "A container for applications and virtual directories which you can access it through one or more unique bindings",
		CreateContext: resourceWebsiteCreate,
		ReadContext:   resourceWebsiteRead,
		UpdateContext: resourceWebsiteUpdate,
		DeleteContext: resourceWebsiteDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importWebSiteState,
		},
		Schema: webSiteResourceSchema(),
	}
}

// webSiteResourceSchema is the site's own attributes plus the nested blocks it
// owns at its root.
func webSiteResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		webSiteSchema.Id: {
			Description: "An unique numeric identifier for the site. This identifier is used in directory names for log files and trace files",
			Type:        schema.TypeString,
			Computed:    true,
		},
		webSiteSchema.State: {
			Description: "The current state of the site",
			Type:        schema.TypeString,
			Computed:    true,
		},
		webSiteSchema.Name: {
			Description: "An unique name for the associated site",
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		webSiteSchema.ApplicationPoolName: {
			Description: "Configures this web site to run in the specified application pool",
			Type:        schema.TypeString,
			Required:    true,
		},
		webSiteSchema.PhysicalPath: {
			Description:      "Physical path to the content for the virtual directory",
			Type:             schema.TypeString,
			Required:         true,
			ValidateDiagFunc: isValidPath(true),
		},
		webSiteSchema.Username: {
			Description: "Username for the user identity that should be impersonated when accessing the physical path for the virtual directory",
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
		},
		webSiteSchema.Password: {
			Description: "Password for the user identity that should be impersonated when accessing the physical path for the virtual directory",
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Default:     "",
		},
		// A site always has bindings, a failed request tracing section and an
		// HSTS section, configured or not, and reading one back writes all
		// three into state. They are computed as well as optional so that
		// what was read stays put when the configuration leaves it out,
		// instead of every plan offering to take it away again.
		webSiteSchema.BindingSchema.Key: {
			Description: "An HTTP binding is a combination of IP address, port and host name (the host name can be a domain name). HTTP.sys listens on the IP/port for incoming requests",
			Type:        schema.TypeSet,
			Optional:    true,
			Computed:    true,
			MinItems:    1,
			Elem: &schema.Resource{
				Schema: webSiteBindingsSchema,
			},
		},
		webSiteSchema.TraceFailedRequestsLoggingSchema.Key: {
			Description: "Configures failed request tracing for the site, which logs detailed diagnostic information for requests that meet configured failure criteria",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: traceFailedRequestsLoggingSchema,
			},
		},
		webSiteSchema.HstsSchema.Key: {
			Description: "Configures HTTP Strict Transport Security (HSTS) for the site",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: hstsSchema,
			},
		},
	}
}

var traceFailedRequestsLoggingSchema = map[string]*schema.Schema{
	webSiteSchema.TraceFailedRequestsLoggingSchema.Enabled: {
		Description: "Whether failed request tracing is enabled for the site",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.TraceFailedRequestsLoggingSchema.Directory: {
		Description: "The directory in which failed request trace log files are stored",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "%SystemDrive%\\inetpub\\logs\\FailedReqLogFiles",
	},
	webSiteSchema.TraceFailedRequestsLoggingSchema.MaxLogFiles: {
		Description:      "Maximum number of failed request trace log files to store",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          50,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
}

var hstsSchema = map[string]*schema.Schema{
	webSiteSchema.HstsSchema.Enabled: {
		Description: "Whether HTTP Strict Transport Security (HSTS) is enabled for the site",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HstsSchema.MaxAge: {
		Description:      "The number of seconds that a client should treat the site as a known HSTS host",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          0,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	webSiteSchema.HstsSchema.IncludeSubDomains: {
		Description: "Whether HSTS applies to all subdomains of the site's host name",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HstsSchema.Preload: {
		Description: "Whether the site opts in to HSTS preload lists supported by major browsers",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HstsSchema.RedirectHttpToHttps: {
		Description: "Whether HTTP requests to the site are redirected to HTTPS",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
}

var webSiteBindingsSchema = map[string]*schema.Schema{
	webSiteSchema.BindingSchema.Protocol: {
		Description:      "Use HTTP if you want the website to have an HTTP binding, or select HTTPS if you want the website to have a Secure Sockets Layer (SSL) binding",
		Type:             schema.TypeString,
		Optional:         true,
		Default:          "http",
		ValidateDiagFunc: validateAllowedValues([]string{"http", "https"}),
	},
	webSiteSchema.BindingSchema.Ip: {
		Description: "An IP address that users can use to access this site",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "*",
	},
	webSiteSchema.BindingSchema.Port: {
		Description:      "The port on which HTTP.sys must listen for requests made to this website",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          80,
		ValidateDiagFunc: isInBetweenValues(1, 65535),
	},
	webSiteSchema.BindingSchema.HostHeader: {
		Description: "A host name if you want to assign one or more host names, also known as domain names, to one computer that uses a single IP address. If you specify a host name, clients must use the host name instead of the IP address to access the website",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	webSiteSchema.BindingSchema.CertificateThumbprint: {
		Description: "The thumbprint of the certificate, in the certificate store specified by certificate_store_name, to bind to this HTTPS binding",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	webSiteSchema.BindingSchema.CertificateStoreName: {
		Description: "The name of the certificate store where the certificate referenced by certificate_thumbprint is located",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "My",
	},
	webSiteSchema.BindingSchema.RequireSni: {
		Description: "Whether Server Name Indication (SNI) is required for this HTTPS binding",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
}

func resourceWebsiteCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	appPoolName := d.Get(webSiteSchema.ApplicationPoolName).(string)
	if err := validateAppPoolExists(client, appPoolName); err != nil {
		return diag.FromErr(err)
	}

	webSiteRequest := mapToWebSite(d)
	webSite, err := client.CreateWebSite(webSiteRequest)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(webSite.Id)
	d.Set(webSiteSchema.State, webSite.State)

	return nil
}

func resourceWebsiteRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	name := d.Get(webSiteSchema.Name).(string)
	webSite, err := client.GetWebSite(name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapWebSiteToResourceData(*webSite, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func resourceWebsiteUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	if d.HasChange(webSiteSchema.ApplicationPoolName) {
		appPoolName := d.Get(webSiteSchema.ApplicationPoolName).(string)
		if err := validateAppPoolExists(client, appPoolName); err != nil {
			return diag.FromErr(err)
		}
	}

	webSite := mapToWebSite(d)
	err := client.UpdateWebSite(webSite)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func resourceWebsiteDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	name := d.Get(webSiteSchema.Name).(string)
	err := client.DeleteWebSite(name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importWebSiteState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	webSiteName := d.Id()
	webSite, err := client.GetWebSite(webSiteName)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapWebSiteToResourceData(*webSite, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapWebSiteToResourceData(webSite agent.WebSite, d *schema.ResourceData) error {
	var err error
	d.SetId(webSite.Id)
	if err = d.Set(webSiteSchema.Name, webSite.Name); err != nil {
		return err
	}
	if err = d.Set(webSiteSchema.ApplicationPoolName, webSite.ApplicationPoolName); err != nil {
		return err
	}
	if err = d.Set(webSiteSchema.State, webSite.State); err != nil {
		return err
	}
	if err = d.Set(webSiteSchema.PhysicalPath, webSite.PhysicalPath); err != nil {
		return err
	}
	if err = d.Set(webSiteSchema.Username, webSite.Username); err != nil {
		return err
	}
	if err = d.Set(webSiteSchema.Password, webSite.Password); err != nil {
		return err
	}

	var bindings []map[string]interface{}
	for _, binding := range webSite.Bindings {
		b := map[string]interface{}{
			webSiteSchema.BindingSchema.Ip:                    binding.Ip,
			webSiteSchema.BindingSchema.Port:                  binding.Port,
			webSiteSchema.BindingSchema.Protocol:              binding.Protocol,
			webSiteSchema.BindingSchema.HostHeader:            binding.HostHeader,
			webSiteSchema.BindingSchema.CertificateThumbprint: binding.CertificateThumbprint,
			webSiteSchema.BindingSchema.CertificateStoreName:  binding.CertificateStoreName,
			webSiteSchema.BindingSchema.RequireSni:            binding.RequireSni,
		}
		bindings = append(bindings, b)
	}

	err = d.Set(webSiteSchema.BindingSchema.Key, bindings)
	if err != nil {
		return err
	}

	traceFailedRequestsLogging := map[string]interface{}{
		webSiteSchema.TraceFailedRequestsLoggingSchema.Enabled:     webSite.TraceFailedRequestsLogging.Enabled,
		webSiteSchema.TraceFailedRequestsLoggingSchema.Directory:   webSite.TraceFailedRequestsLogging.Directory,
		webSiteSchema.TraceFailedRequestsLoggingSchema.MaxLogFiles: webSite.TraceFailedRequestsLogging.MaxLogFiles,
	}
	if err = d.Set(webSiteSchema.TraceFailedRequestsLoggingSchema.Key, []interface{}{traceFailedRequestsLogging}); err != nil {
		return err
	}

	hsts := map[string]interface{}{
		webSiteSchema.HstsSchema.Enabled:             webSite.Hsts.Enabled,
		webSiteSchema.HstsSchema.MaxAge:              webSite.Hsts.MaxAge,
		webSiteSchema.HstsSchema.IncludeSubDomains:   webSite.Hsts.IncludeSubDomains,
		webSiteSchema.HstsSchema.Preload:             webSite.Hsts.Preload,
		webSiteSchema.HstsSchema.RedirectHttpToHttps: webSite.Hsts.RedirectHttpToHttps,
	}
	err = d.Set(webSiteSchema.HstsSchema.Key, []interface{}{hsts})
	return err
}

func mapToWebSite(d *schema.ResourceData) agent.WebSite {
	bindings := []agent.Binding{}

	bindingsList := d.Get(webSiteSchema.BindingSchema.Key).(*schema.Set).List()
	if len(bindingsList) > 0 {
		for _, binding := range bindingsList {
			bindingResource := binding.(map[string]interface{})
			bindings = append(bindings, agent.Binding{
				Ip:                    bindingResource[webSiteSchema.BindingSchema.Ip].(string),
				Port:                  bindingResource[webSiteSchema.BindingSchema.Port].(int),
				Protocol:              bindingResource[webSiteSchema.BindingSchema.Protocol].(string),
				HostHeader:            bindingResource[webSiteSchema.BindingSchema.HostHeader].(string),
				CertificateThumbprint: bindingResource[webSiteSchema.BindingSchema.CertificateThumbprint].(string),
				CertificateStoreName:  bindingResource[webSiteSchema.BindingSchema.CertificateStoreName].(string),
				RequireSni:            bindingResource[webSiteSchema.BindingSchema.RequireSni].(bool),
			})
		}
	} else {
		bindings = append(bindings, agent.Binding{
			Ip:                    webSiteBindingsSchema[webSiteSchema.BindingSchema.Ip].Default.(string),
			Port:                  webSiteBindingsSchema[webSiteSchema.BindingSchema.Port].Default.(int),
			Protocol:              webSiteBindingsSchema[webSiteSchema.BindingSchema.Protocol].Default.(string),
			HostHeader:            webSiteBindingsSchema[webSiteSchema.BindingSchema.HostHeader].Default.(string),
			CertificateThumbprint: webSiteBindingsSchema[webSiteSchema.BindingSchema.CertificateThumbprint].Default.(string),
			CertificateStoreName:  webSiteBindingsSchema[webSiteSchema.BindingSchema.CertificateStoreName].Default.(string),
			RequireSni:            webSiteBindingsSchema[webSiteSchema.BindingSchema.RequireSni].Default.(bool),
		})
	}

	return agent.WebSite{
		Name:                       d.Get(webSiteSchema.Name).(string),
		PhysicalPath:               d.Get(webSiteSchema.PhysicalPath).(string),
		Username:                   d.Get(webSiteSchema.Username).(string),
		Password:                   d.Get(webSiteSchema.Password).(string),
		ApplicationPoolName:        d.Get(webSiteSchema.ApplicationPoolName).(string),
		Bindings:                   bindings,
		TraceFailedRequestsLogging: mapToTraceFailedRequestsLogging(d),
		Hsts:                       mapToHsts(d),
	}
}

func mapToTraceFailedRequestsLogging(d *schema.ResourceData) agent.TraceFailedRequestsLogging {
	traceList := d.Get(webSiteSchema.TraceFailedRequestsLoggingSchema.Key).([]interface{})
	if len(traceList) == 0 {
		return agent.TraceFailedRequestsLogging{
			Enabled:     traceFailedRequestsLoggingSchema[webSiteSchema.TraceFailedRequestsLoggingSchema.Enabled].Default.(bool),
			Directory:   traceFailedRequestsLoggingSchema[webSiteSchema.TraceFailedRequestsLoggingSchema.Directory].Default.(string),
			MaxLogFiles: traceFailedRequestsLoggingSchema[webSiteSchema.TraceFailedRequestsLoggingSchema.MaxLogFiles].Default.(int),
		}
	}

	traceResource := traceList[0].(map[string]interface{})
	return agent.TraceFailedRequestsLogging{
		Enabled:     traceResource[webSiteSchema.TraceFailedRequestsLoggingSchema.Enabled].(bool),
		Directory:   traceResource[webSiteSchema.TraceFailedRequestsLoggingSchema.Directory].(string),
		MaxLogFiles: traceResource[webSiteSchema.TraceFailedRequestsLoggingSchema.MaxLogFiles].(int),
	}
}

func mapToHsts(d *schema.ResourceData) agent.Hsts {
	hstsList := d.Get(webSiteSchema.HstsSchema.Key).([]interface{})
	if len(hstsList) == 0 {
		return agent.Hsts{
			Enabled:             hstsSchema[webSiteSchema.HstsSchema.Enabled].Default.(bool),
			MaxAge:              hstsSchema[webSiteSchema.HstsSchema.MaxAge].Default.(int),
			IncludeSubDomains:   hstsSchema[webSiteSchema.HstsSchema.IncludeSubDomains].Default.(bool),
			Preload:             hstsSchema[webSiteSchema.HstsSchema.Preload].Default.(bool),
			RedirectHttpToHttps: hstsSchema[webSiteSchema.HstsSchema.RedirectHttpToHttps].Default.(bool),
		}
	}

	hstsResource := hstsList[0].(map[string]interface{})
	return agent.Hsts{
		Enabled:             hstsResource[webSiteSchema.HstsSchema.Enabled].(bool),
		MaxAge:              hstsResource[webSiteSchema.HstsSchema.MaxAge].(int),
		IncludeSubDomains:   hstsResource[webSiteSchema.HstsSchema.IncludeSubDomains].(bool),
		Preload:             hstsResource[webSiteSchema.HstsSchema.Preload].(bool),
		RedirectHttpToHttps: hstsResource[webSiteSchema.HstsSchema.RedirectHttpToHttps].(bool),
	}
}
