package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceHttpRedirect() *schema.Resource {
	return &schema.Resource{
		Description:   "Configures HTTP redirection at a path below a web site's root, such as an application or virtual directory. The site root itself is configured with the http_redirect block on iis_web_site rather than here.",
		CreateContext: resourceHttpRedirectCreateUpdate,
		ReadContext:   resourceHttpRedirectRead,
		UpdateContext: resourceHttpRedirectCreateUpdate,
		DeleteContext: resourceHttpRedirectDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importHttpRedirectState,
		},
		Schema: map[string]*schema.Schema{
			httpRedirectSchema.Id: {
				Description: "An unique identifier for this HTTP redirect configuration",
				Type:        schema.TypeString,
				Computed:    true,
			},
			httpRedirectSchema.Site: {
				Description: "The web site under which this HTTP redirect configuration applies",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			httpRedirectSchema.Path: {
				Description: "The application or virtual path under which this HTTP redirect configuration applies. Use '/' for the site root",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "/",
			},
			httpRedirectSchema.Enabled: {
				Description: "Whether requests are redirected to the configured destination",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			httpRedirectSchema.Destination: {
				Description: "The destination URL to which requests will be redirected",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
			},
			httpRedirectSchema.ExactDestination: {
				Description: "Whether requests are redirected to the exact destination instead of relative to the destination",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			httpRedirectSchema.ChildOnly: {
				Description: "Whether redirection only applies to requests to content within the directory, and not to the content itself",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			httpRedirectSchema.HttpResponseCode: {
				Description:      "The HTTP status code returned for the redirect (301, 302, 307, 308)",
				Type:             schema.TypeInt,
				Optional:         true,
				Default:          302,
				ValidateDiagFunc: validateAllowedIntValues([]int{301, 302, 307, 308}),
			},
		},
	}
}

func resourceHttpRedirectCreateUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	httpRedirect := mapToHttpRedirect(d)
	if err := client.SetHttpRedirect(httpRedirect); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(httpRedirectId(httpRedirect.Site, httpRedirect.Path))
	return resourceHttpRedirectRead(ctx, d, m)
}

func resourceHttpRedirectRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(httpRedirectSchema.Site).(string)
	path := d.Get(httpRedirectSchema.Path).(string)
	httpRedirect, err := client.GetHttpRedirect(site, path)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapHttpRedirectToResourceData(*httpRedirect, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceHttpRedirectDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(httpRedirectSchema.Site).(string)
	path := d.Get(httpRedirectSchema.Path).(string)
	if err := client.ResetHttpRedirect(site, path); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return diag.Diagnostics{
		{
			Severity: diag.Warning,
			Summary:  "HTTP redirect settings reset to IIS defaults",
			Detail:   "This resource does not remove the httpRedirect configuration section (it always exists on the location); instead, it has been reset to IIS defaults (disabled).",
		},
	}
}

func importHttpRedirectState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.SplitN(id, "_", 2)
	if len(parts) < 2 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{path}'")
	}

	site := parts[0]
	path := parts[1]
	httpRedirect, err := client.GetHttpRedirect(site, path)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapHttpRedirectToResourceData(*httpRedirect, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func httpRedirectId(site string, path string) string {
	return site + "_" + strings.Trim(path, "/")
}

func mapHttpRedirectToResourceData(httpRedirect agent.HttpRedirect, d *schema.ResourceData) error {
	var err error
	d.SetId(httpRedirectId(httpRedirect.Site, httpRedirect.Path))
	if err = d.Set(httpRedirectSchema.Site, httpRedirect.Site); err != nil {
		return err
	}
	if err = d.Set(httpRedirectSchema.Path, httpRedirect.Path); err != nil {
		return err
	}
	if err = d.Set(httpRedirectSchema.Enabled, httpRedirect.Enabled); err != nil {
		return err
	}
	if err = d.Set(httpRedirectSchema.Destination, httpRedirect.Destination); err != nil {
		return err
	}
	if err = d.Set(httpRedirectSchema.ExactDestination, httpRedirect.ExactDestination); err != nil {
		return err
	}
	if err = d.Set(httpRedirectSchema.ChildOnly, httpRedirect.ChildOnly); err != nil {
		return err
	}
	err = d.Set(httpRedirectSchema.HttpResponseCode, int(httpRedirect.HttpResponseCode))
	return err
}

func mapToHttpRedirect(d *schema.ResourceData) agent.HttpRedirect {
	return agent.HttpRedirect{
		Site:             d.Get(httpRedirectSchema.Site).(string),
		Path:             d.Get(httpRedirectSchema.Path).(string),
		Enabled:          d.Get(httpRedirectSchema.Enabled).(bool),
		Destination:      d.Get(httpRedirectSchema.Destination).(string),
		ExactDestination: d.Get(httpRedirectSchema.ExactDestination).(bool),
		ChildOnly:        d.Get(httpRedirectSchema.ChildOnly).(bool),
		HttpResponseCode: agent.HttpResponseCode(d.Get(httpRedirectSchema.HttpResponseCode).(int)),
	}
}
