package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceVirtualDirectory() *schema.Resource {
	return &schema.Resource{

		CreateContext: resourceVirtualDirectoryCreate,
		ReadContext:   resourceVirtualDirectoryRead,
		UpdateContext: resourceVirtualDirectoryUpdate,
		DeleteContext: resourceVirtualDirectoryDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importVirtualDirectoryState,
		},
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
				ForceNew:    true,
			},
			virtualDirectorySchema.Site: {
				Description: "The web site under which this virtual directory will be created",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			virtualDirectorySchema.ApplicationPath: {
				Description: "The application path under which this virtual directory will be created. Use '/' for the site root application",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			virtualDirectorySchema.PhysicalPath: {
				Description:      "Physical path to the content for the virtual directory",
				Type:             schema.TypeString,
				Required:         true,
				ValidateDiagFunc: isValidPath(true),
			},
			virtualDirectorySchema.Username: {
				Description: "Username for the identity that should be impersonated when accessing the physical path for the virtual directory",
				Type:        schema.TypeString,
				Optional:    true,
			},
			virtualDirectorySchema.Password: {
				Description: "Password for the user identity that should be impersonated when accessing the physical path for the virtual directory",
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func resourceVirtualDirectoryRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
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

func resourceVirtualDirectoryCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	virtualDirectoryRequest := mapToVirtualDirectory(d)
	virtualDirectory, err := client.CreateVirtualDirectory(virtualDirectoryRequest)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(virtualDirectory.Id)
	return nil
}

func resourceVirtualDirectoryUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	virtualDirectoryRequest := mapToVirtualDirectory(d)
	err := client.UpdateVirtualDirectory(virtualDirectoryRequest)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func resourceVirtualDirectoryDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(virtualDirectorySchema.Site).(string)
	applicationPath := d.Get(virtualDirectorySchema.ApplicationPath).(string)
	name := d.Get(virtualDirectorySchema.Name).(string)
	err := client.DeleteVirtualDirectory(site, applicationPath, name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importVirtualDirectoryState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.Split(id, "_")
	if len(parts) < 3 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{application_path}_{virtual_directory_name}'")
	}

	site := parts[0]
	name := parts[len(parts)-1]
	applicationPath := strings.Join(parts[1:len(parts)-1], "_")

	virtualDirectory, err := client.GetVirtualDirectory(site, applicationPath, name)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapVirtualDirectoryToResourceData(*virtualDirectory, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapVirtualDirectoryToResourceData(virtualDirectory agent.VirtualDirectory, d *schema.ResourceData) error {
	var err error
	d.SetId(virtualDirectory.Id)
	if err = d.Set(virtualDirectorySchema.Name, virtualDirectory.Name); err != nil {
		return err
	}
	if err = d.Set(virtualDirectorySchema.PhysicalPath, virtualDirectory.PhysicalPath); err != nil {
		return err
	}
	if err = d.Set(virtualDirectorySchema.Username, virtualDirectory.Username); err != nil {
		return err
	}
	if err = d.Set(virtualDirectorySchema.Password, virtualDirectory.Password); err != nil {
		return err
	}
	if err = d.Set(virtualDirectorySchema.Site, virtualDirectory.Site); err != nil {
		return err
	}
	if err = d.Set(virtualDirectorySchema.ApplicationPath, virtualDirectory.ApplicationPath); err != nil {
		return err
	}

	return nil
}

func mapToVirtualDirectory(d *schema.ResourceData) agent.VirtualDirectory {
	return agent.VirtualDirectory{
		Name:            d.Get(virtualDirectorySchema.Name).(string),
		Site:            d.Get(virtualDirectorySchema.Site).(string),
		ApplicationPath: d.Get(virtualDirectorySchema.ApplicationPath).(string),
		PhysicalPath:    d.Get(virtualDirectorySchema.PhysicalPath).(string),
		Username:        d.Get(virtualDirectorySchema.Username).(string),
		Password:        d.Get(virtualDirectorySchema.Password).(string),
	}
}
