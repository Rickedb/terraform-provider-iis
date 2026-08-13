package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceFtpSite() *schema.Resource {
	return &schema.Resource{
		Description:   "A site served over FTP, with its own bindings and physical path",
		CreateContext: resourceFtpSiteCreate,
		ReadContext:   resourceFtpSiteRead,
		UpdateContext: resourceFtpSiteUpdate,
		DeleteContext: resourceFtpSiteDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importFtpSiteState,
		},
		Schema: ftpSiteResourceSchema(),
	}
}

// ftpSiteResourceSchema is the site's own attributes plus its bindings.
func ftpSiteResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		ftpSiteSchema.Id: {
			Description: "An unique numeric identifier for the site. This identifier is used in directory names for log files and trace files",
			Type:        schema.TypeString,
			Computed:    true,
		},
		ftpSiteSchema.State: {
			Description: "The current state of the site",
			Type:        schema.TypeString,
			Computed:    true,
		},
		ftpSiteSchema.Name: {
			Description: "An unique name for the associated site",
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		ftpSiteSchema.PhysicalPath: {
			Description:      "Physical path to the content served by the FTP site. It is created on the host when it does not exist yet",
			Type:             schema.TypeString,
			Required:         true,
			ValidateDiagFunc: isValidPath(true),
		},
		ftpSiteSchema.Username: {
			Description: "Username for the user identity that should be impersonated when accessing the physical path",
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
		},
		ftpSiteSchema.Password: {
			Description: "Password for the user identity that should be impersonated when accessing the physical path",
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Default:     "",
		},
		ftpSiteSchema.ServerAutoStart: {
			Description: "Whether the FTP site is started automatically when the FTP service starts",
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
		},
		ftpSiteSchema.AllowUtf8: {
			Description: "Whether file and directory names are exchanged with clients as UTF-8",
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
		},
		// A site always has bindings, configured or not, and reading it back
		// writes them into state. They are computed as well as optional so
		// that what was read stays put when the configuration leaves them out,
		// instead of every plan offering to take them away again.
		ftpSiteSchema.BindingSchema.Key: {
			Description: "An FTP binding is a combination of IP address, port and host name the FTP service listens on for this site",
			Type:        schema.TypeSet,
			Optional:    true,
			Computed:    true,
			MinItems:    1,
			Elem: &schema.Resource{
				Schema: ftpBindingBlockSchema,
			},
		},
	}
}

var ftpBindingBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.BindingSchema.Ip: {
		Description: "An IP address that clients can use to reach this site",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "*",
	},
	ftpSiteSchema.BindingSchema.Port: {
		Description:      "The port the FTP service listens on for requests made to this site",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          21,
		ValidateDiagFunc: isInBetweenValues(1, 65535),
	},
	ftpSiteSchema.BindingSchema.HostHeader: {
		Description: "A host name clients must connect with to reach this site, so that several sites can share one IP address and port. Clients have to support virtual host names to use it",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
}

func resourceFtpSiteCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	ftpSite, err := client.CreateFtpSite(mapToFtpSite(d))
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(ftpSite.Id)
	d.Set(ftpSiteSchema.State, ftpSite.State)

	return nil
}

func resourceFtpSiteRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	name := d.Get(ftpSiteSchema.Name).(string)
	ftpSite, err := client.GetFtpSite(name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapFtpSiteToResourceData(*ftpSite, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func resourceFtpSiteUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	if err := client.UpdateFtpSite(mapToFtpSite(d)); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFtpSiteDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	if err := client.DeleteFtpSite(d.Get(ftpSiteSchema.Name).(string)); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importFtpSiteState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	ftpSite, err := client.GetFtpSite(d.Id())
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapFtpSiteToResourceData(*ftpSite, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapFtpSiteToResourceData(ftpSite agent.FtpSite, d *schema.ResourceData) error {
	d.SetId(ftpSite.Id)

	for key, value := range map[string]interface{}{
		ftpSiteSchema.Name:            ftpSite.Name,
		ftpSiteSchema.State:           ftpSite.State,
		ftpSiteSchema.PhysicalPath:    ftpSite.PhysicalPath,
		ftpSiteSchema.Username:        ftpSite.Username,
		ftpSiteSchema.Password:        ftpSite.Password,
		ftpSiteSchema.ServerAutoStart: ftpSite.ServerAutoStart,
		ftpSiteSchema.AllowUtf8:       ftpSite.AllowUtf8,
	} {
		if err := d.Set(key, value); err != nil {
			return err
		}
	}

	bindings := make([]interface{}, 0, len(ftpSite.Bindings))
	for _, binding := range ftpSite.Bindings {
		bindings = append(bindings, map[string]interface{}{
			ftpSiteSchema.BindingSchema.Ip:         binding.Ip,
			ftpSiteSchema.BindingSchema.Port:       binding.Port,
			ftpSiteSchema.BindingSchema.HostHeader: binding.HostHeader,
		})
	}

	return d.Set(ftpSiteSchema.BindingSchema.Key, bindings)
}

func mapToFtpSite(d *schema.ResourceData) agent.FtpSite {
	bindings := []agent.FtpBinding{}
	for _, entry := range d.Get(ftpSiteSchema.BindingSchema.Key).(*schema.Set).List() {
		block := entry.(map[string]interface{})
		bindings = append(bindings, agent.FtpBinding{
			Ip:         block[ftpSiteSchema.BindingSchema.Ip].(string),
			Port:       block[ftpSiteSchema.BindingSchema.Port].(int),
			HostHeader: block[ftpSiteSchema.BindingSchema.HostHeader].(string),
		})
	}
	if len(bindings) == 0 {
		bindings = append(bindings, agent.FtpBinding{
			Ip:         ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.Ip].Default.(string),
			Port:       ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.Port].Default.(int),
			HostHeader: ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.HostHeader].Default.(string),
		})
	}

	return agent.FtpSite{
		Name:            d.Get(ftpSiteSchema.Name).(string),
		PhysicalPath:    d.Get(ftpSiteSchema.PhysicalPath).(string),
		Username:        d.Get(ftpSiteSchema.Username).(string),
		Password:        d.Get(ftpSiteSchema.Password).(string),
		ServerAutoStart: d.Get(ftpSiteSchema.ServerAutoStart).(bool),
		AllowUtf8:       d.Get(ftpSiteSchema.AllowUtf8).(bool),
		Bindings:        bindings,
	}
}
