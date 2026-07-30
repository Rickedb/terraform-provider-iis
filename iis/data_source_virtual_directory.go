package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func dataSourceVirtualDirectory() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceVirtualDirectoryRead,
		Schema: map[string]*schema.Schema{
			virtualDirectorySchema.Id: {
				Description: "An unique identifier for the virtual directory",
				Type:        schema.TypeString,
				Computed:    true,
			},
			virtualDirectorySchema.Name: {
				Description: "An unique name for the virtual directory",
				Type:        schema.TypeString,
				Required:    true,
			},
			virtualDirectorySchema.Site: {
				Description: "The web site under which this virtual directory is created",
				Type:        schema.TypeString,
				Required:    true,
			},
			virtualDirectorySchema.ApplicationPath: {
				Description: "The application path under which this virtual directory is created",
				Type:        schema.TypeString,
				Required:    true,
			},
			virtualDirectorySchema.PhysicalPath: {
				Description: "Physical path to the content for the virtual directory",
				Type:        schema.TypeString,
				Computed:    true,
			},
			virtualDirectorySchema.Username: {
				Description: "Username for the identity that should be impersonated when accessing the physical path for the virtual directory",
				Type:        schema.TypeString,
				Computed:    true,
			},
			virtualDirectorySchema.Password: {
				Description: "Password for the user identity that should be impersonated when accessing the physical path for the virtual directory",
				Type:        schema.TypeString,
				Computed:    true,
				Sensitive:   true,
			},
		},
	}
}

func dataSourceVirtualDirectoryRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(virtualDirectorySchema.Site).(string)
	applicationPath := d.Get(virtualDirectorySchema.ApplicationPath).(string)
	name := d.Get(virtualDirectorySchema.Name).(string)
	virtualDirectory, err := client.GetVirtualDirectory(site, applicationPath, name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapVirtualDirectoryToResourceData(*virtualDirectory, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}
