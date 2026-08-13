package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceAuthentication() *schema.Resource {
	return &schema.Resource{
		Description:   "Configures authentication at a path below a web site's root, such as an application or virtual directory. The site root itself is configured with the authentication block on iis_web_site rather than here.",
		CreateContext: resourceAuthenticationCreateUpdate,
		ReadContext:   resourceAuthenticationRead,
		UpdateContext: resourceAuthenticationCreateUpdate,
		DeleteContext: resourceAuthenticationDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importAuthenticationState,
		},
		Schema: map[string]*schema.Schema{
			authenticationSchema.Id: {
				Description: "An unique identifier for this authentication configuration",
				Type:        schema.TypeString,
				Computed:    true,
			},
			authenticationSchema.Site: {
				Description: "The web site under which this authentication configuration applies",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			authenticationSchema.Path: {
				Description: "The application or virtual path under which this authentication configuration applies. Use '/' for the site root",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "/",
			},
			authenticationSchema.AnonymousKey: {
				Description: "Configures anonymous authentication",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						authenticationSchema.Anonymous.Enabled: {
							Description: "Whether anonymous authentication is enabled",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     true,
						},
						authenticationSchema.Anonymous.Username: {
							Description: "The username of the account used for anonymous authentication. Leave empty to use the built-in IUSR account",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "",
						},
						authenticationSchema.Anonymous.Password: {
							Description: "The password of the account used for anonymous authentication",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "",
							Sensitive:   true,
						},
					},
				},
			},
			authenticationSchema.WindowsKey: {
				Description: "Configures Windows authentication",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						authenticationSchema.Windows.Enabled: {
							Description: "Whether Windows authentication is enabled",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
						},
					},
				},
			},
			authenticationSchema.BasicKey: {
				Description: "Configures Basic authentication",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						authenticationSchema.Basic.Enabled: {
							Description: "Whether Basic authentication is enabled",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
						},
						authenticationSchema.Basic.DefaultLogonDomain: {
							Description: "The default domain to use for Basic authentication when a domain is not supplied by the client",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "",
						},
						authenticationSchema.Basic.Realm: {
							Description: "The realm to use for Basic authentication",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "",
						},
					},
				},
			},
		},
	}
}

func resourceAuthenticationCreateUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	authentication := mapToAuthentication(d)
	if err := client.SetAuthentication(authentication); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(authenticationId(authentication.Site, authentication.Path))
	return resourceAuthenticationRead(ctx, d, m)
}

func resourceAuthenticationRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(authenticationSchema.Site).(string)
	path := d.Get(authenticationSchema.Path).(string)
	authentication, err := client.GetAuthentication(site, path)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapAuthenticationToResourceData(*authentication, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceAuthenticationDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(authenticationSchema.Site).(string)
	path := d.Get(authenticationSchema.Path).(string)
	if err := client.ResetAuthentication(site, path); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return diag.Diagnostics{
		{
			Severity: diag.Warning,
			Summary:  "Authentication settings reset to IIS defaults",
			Detail:   "This resource does not remove the authentication configuration section (it always exists on the location); instead, it has been reset to IIS defaults (anonymous authentication enabled, Windows and Basic authentication disabled).",
		},
	}
}

func importAuthenticationState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.SplitN(id, "_", 2)
	if len(parts) < 2 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{path}'")
	}

	site := parts[0]
	path := parts[1]
	authentication, err := client.GetAuthentication(site, path)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapAuthenticationToResourceData(*authentication, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func authenticationId(site string, path string) string {
	return site + "_" + strings.Trim(path, "/")
}

func mapAuthenticationToResourceData(authentication agent.Authentication, d *schema.ResourceData) error {
	var err error
	d.SetId(authenticationId(authentication.Site, authentication.Path))
	if err = d.Set(authenticationSchema.Site, authentication.Site); err != nil {
		return err
	}
	if err = d.Set(authenticationSchema.Path, authentication.Path); err != nil {
		return err
	}

	anonymous := map[string]interface{}{
		authenticationSchema.Anonymous.Enabled:  authentication.Anonymous.Enabled,
		authenticationSchema.Anonymous.Username: authentication.Anonymous.Username,
		authenticationSchema.Anonymous.Password: authentication.Anonymous.Password,
	}
	if err = d.Set(authenticationSchema.AnonymousKey, []interface{}{anonymous}); err != nil {
		return err
	}

	windows := map[string]interface{}{
		authenticationSchema.Windows.Enabled: authentication.Windows.Enabled,
	}
	if err = d.Set(authenticationSchema.WindowsKey, []interface{}{windows}); err != nil {
		return err
	}

	basic := map[string]interface{}{
		authenticationSchema.Basic.Enabled:            authentication.Basic.Enabled,
		authenticationSchema.Basic.DefaultLogonDomain: authentication.Basic.DefaultLogonDomain,
		authenticationSchema.Basic.Realm:              authentication.Basic.Realm,
	}
	err = d.Set(authenticationSchema.BasicKey, []interface{}{basic})
	return err
}

func mapToAuthentication(d *schema.ResourceData) agent.Authentication {
	anonymous := agent.AnonymousAuthentication{Enabled: true}
	if list := d.Get(authenticationSchema.AnonymousKey).([]interface{}); len(list) > 0 {
		item := list[0].(map[string]interface{})
		anonymous = agent.AnonymousAuthentication{
			Enabled:  item[authenticationSchema.Anonymous.Enabled].(bool),
			Username: item[authenticationSchema.Anonymous.Username].(string),
			Password: item[authenticationSchema.Anonymous.Password].(string),
		}
	}

	windows := agent.WindowsAuthentication{}
	if list := d.Get(authenticationSchema.WindowsKey).([]interface{}); len(list) > 0 {
		item := list[0].(map[string]interface{})
		windows = agent.WindowsAuthentication{
			Enabled: item[authenticationSchema.Windows.Enabled].(bool),
		}
	}

	basic := agent.BasicAuthentication{}
	if list := d.Get(authenticationSchema.BasicKey).([]interface{}); len(list) > 0 {
		item := list[0].(map[string]interface{})
		basic = agent.BasicAuthentication{
			Enabled:            item[authenticationSchema.Basic.Enabled].(bool),
			DefaultLogonDomain: item[authenticationSchema.Basic.DefaultLogonDomain].(string),
			Realm:              item[authenticationSchema.Basic.Realm].(string),
		}
	}

	return agent.Authentication{
		Site:      d.Get(authenticationSchema.Site).(string),
		Path:      d.Get(authenticationSchema.Path).(string),
		Anonymous: anonymous,
		Windows:   windows,
		Basic:     basic,
	}
}
