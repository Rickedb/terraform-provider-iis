package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceDirectoryBrowsing() *schema.Resource {
	return &schema.Resource{
		Description:   "Configures directory browsing at a path below a web site's root, such as an application or virtual directory. The site root itself is configured with the directory_browsing block on iis_web_site rather than here.",
		CreateContext: resourceDirectoryBrowsingCreateUpdate,
		ReadContext:   resourceDirectoryBrowsingRead,
		UpdateContext: resourceDirectoryBrowsingCreateUpdate,
		DeleteContext: resourceDirectoryBrowsingDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importDirectoryBrowsingState,
		},
		Schema: map[string]*schema.Schema{
			directoryBrowsingSchema.Id: {
				Description: "An unique identifier for this directory browsing configuration",
				Type:        schema.TypeString,
				Computed:    true,
			},
			directoryBrowsingSchema.Site: {
				Description: "The web site under which this directory browsing configuration applies",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			directoryBrowsingSchema.Path: {
				Description: "The application or virtual path under which this directory browsing configuration applies. Use '/' for the site root",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "/",
			},
			directoryBrowsingSchema.Enabled: {
				Description: "Whether directory browsing is enabled",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
		},
	}
}

func resourceDirectoryBrowsingCreateUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	directoryBrowsing := mapToDirectoryBrowsing(d)
	if err := client.SetDirectoryBrowsing(directoryBrowsing); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(directoryBrowsingId(directoryBrowsing.Site, directoryBrowsing.Path))
	return resourceDirectoryBrowsingRead(ctx, d, m)
}

func resourceDirectoryBrowsingRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(directoryBrowsingSchema.Site).(string)
	path := d.Get(directoryBrowsingSchema.Path).(string)
	directoryBrowsing, err := client.GetDirectoryBrowsing(site, path)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapDirectoryBrowsingToResourceData(*directoryBrowsing, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceDirectoryBrowsingDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(directoryBrowsingSchema.Site).(string)
	path := d.Get(directoryBrowsingSchema.Path).(string)
	if err := client.ResetDirectoryBrowsing(site, path); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return diag.Diagnostics{
		{
			Severity: diag.Warning,
			Summary:  "Directory browsing settings reset to IIS defaults",
			Detail:   "This resource does not remove the directoryBrowse configuration section (it always exists on the location); instead, it has been reset to the IIS default (disabled).",
		},
	}
}

func importDirectoryBrowsingState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.SplitN(id, "_", 2)
	if len(parts) < 2 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{path}'")
	}

	site := parts[0]
	path := parts[1]
	directoryBrowsing, err := client.GetDirectoryBrowsing(site, path)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapDirectoryBrowsingToResourceData(*directoryBrowsing, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func directoryBrowsingId(site string, path string) string {
	return site + "_" + strings.Trim(path, "/")
}

func mapDirectoryBrowsingToResourceData(directoryBrowsing agent.DirectoryBrowsing, d *schema.ResourceData) error {
	var err error
	d.SetId(directoryBrowsingId(directoryBrowsing.Site, directoryBrowsing.Path))
	if err = d.Set(directoryBrowsingSchema.Site, directoryBrowsing.Site); err != nil {
		return err
	}
	if err = d.Set(directoryBrowsingSchema.Path, directoryBrowsing.Path); err != nil {
		return err
	}
	err = d.Set(directoryBrowsingSchema.Enabled, directoryBrowsing.Enabled)
	return err
}

func mapToDirectoryBrowsing(d *schema.ResourceData) agent.DirectoryBrowsing {
	return agent.DirectoryBrowsing{
		Site:    d.Get(directoryBrowsingSchema.Site).(string),
		Path:    d.Get(directoryBrowsingSchema.Path).(string),
		Enabled: d.Get(directoryBrowsingSchema.Enabled).(bool),
	}
}
