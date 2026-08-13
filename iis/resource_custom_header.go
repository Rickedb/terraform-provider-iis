package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceCustomHeader() *schema.Resource {
	return &schema.Resource{
		Description:   "Configures a custom HTTP response header at a path below a web site's root, such as an application or virtual directory. The site root itself is configured with the custom_header block on iis_web_site rather than here.",
		CreateContext: resourceCustomHeaderCreate,
		ReadContext:   resourceCustomHeaderRead,
		UpdateContext: resourceCustomHeaderUpdate,
		DeleteContext: resourceCustomHeaderDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importCustomHeaderState,
		},
		Schema: map[string]*schema.Schema{
			customHeaderSchema.Id: {
				Description: "An unique identifier for this custom header",
				Type:        schema.TypeString,
				Computed:    true,
			},
			customHeaderSchema.Site: {
				Description: "The web site under which this custom header applies",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			customHeaderSchema.Path: {
				Description: "The application or virtual path under which this custom header applies. Use '/' for the site root",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "/",
			},
			customHeaderSchema.Name: {
				Description: "The name of the custom HTTP response header",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			customHeaderSchema.Value: {
				Description: "The value of the custom HTTP response header",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}

func resourceCustomHeaderCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	customHeaderRequest := mapToCustomHeader(d)
	customHeader, err := client.CreateCustomHeader(customHeaderRequest)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(customHeader.Id)
	return nil
}

func resourceCustomHeaderRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(customHeaderSchema.Site).(string)
	path := d.Get(customHeaderSchema.Path).(string)
	name := d.Get(customHeaderSchema.Name).(string)
	customHeader, err := client.GetCustomHeader(site, path, name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapCustomHeaderToResourceData(*customHeader, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceCustomHeaderUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	customHeaderRequest := mapToCustomHeader(d)
	if err := client.UpdateCustomHeader(customHeaderRequest); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func resourceCustomHeaderDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(customHeaderSchema.Site).(string)
	path := d.Get(customHeaderSchema.Path).(string)
	name := d.Get(customHeaderSchema.Name).(string)
	err := client.DeleteCustomHeader(site, path, name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importCustomHeaderState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.Split(id, "_")
	if len(parts) < 3 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{path}_{name}'")
	}

	site := parts[0]
	name := parts[len(parts)-1]
	path := strings.Join(parts[1:len(parts)-1], "_")

	customHeader, err := client.GetCustomHeader(site, path, name)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapCustomHeaderToResourceData(*customHeader, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapCustomHeaderToResourceData(customHeader agent.CustomHeader, d *schema.ResourceData) error {
	var err error
	d.SetId(customHeader.Id)
	if err = d.Set(customHeaderSchema.Site, customHeader.Site); err != nil {
		return err
	}
	if err = d.Set(customHeaderSchema.Path, customHeader.Path); err != nil {
		return err
	}
	if err = d.Set(customHeaderSchema.Name, customHeader.Name); err != nil {
		return err
	}
	err = d.Set(customHeaderSchema.Value, customHeader.Value)
	return err
}

func mapToCustomHeader(d *schema.ResourceData) agent.CustomHeader {
	return agent.CustomHeader{
		Site:  d.Get(customHeaderSchema.Site).(string),
		Path:  d.Get(customHeaderSchema.Path).(string),
		Name:  d.Get(customHeaderSchema.Name).(string),
		Value: d.Get(customHeaderSchema.Value).(string),
	}
}
