package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// Authentication covers the three schemes this provider manages - anonymous,
// Windows and Basic - which IIS keeps as three separate configuration sections
// per location, written together here.
//
// Writing them is not free: IIS locks anonymousAuthentication and
// basicAuthentication at the server level by default, and a write fails
// outright until the host unlocks them. A location that says nothing about
// authentication therefore has to be left alone rather than asserted over.

var authenticationBlockSchema = map[string]*schema.Schema{
	webSiteSchema.AuthenticationSchema.AnonymousKey: {
		Description: "Configures anonymous authentication",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				webSiteSchema.AuthenticationSchema.Anonymous.Enabled: {
					Description: "Whether anonymous authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     true,
				},
				webSiteSchema.AuthenticationSchema.Anonymous.Username: {
					Description: "The username of the account used for anonymous authentication. Leave empty to use the built-in IUSR account",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
				},
				webSiteSchema.AuthenticationSchema.Anonymous.Password: {
					Description: "The password of the account used for anonymous authentication",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
					Sensitive:   true,
				},
			},
		},
	},
	webSiteSchema.AuthenticationSchema.WindowsKey: {
		Description: "Configures Windows authentication",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				webSiteSchema.AuthenticationSchema.Windows.Enabled: {
					Description: "Whether Windows authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	},
	webSiteSchema.AuthenticationSchema.BasicKey: {
		Description: "Configures Basic authentication",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				webSiteSchema.AuthenticationSchema.Basic.Enabled: {
					Description: "Whether Basic authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
				},
				webSiteSchema.AuthenticationSchema.Basic.DefaultLogonDomain: {
					Description: "The default domain to use for Basic authentication when a domain is not supplied by the client",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
				},
				webSiteSchema.AuthenticationSchema.Basic.Realm: {
					Description: "The realm to use for Basic authentication",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
				},
			},
		},
	},
}

func authenticationBlock() *schema.Schema {
	return &schema.Schema{
		Description: "Configures authentication for the site root. Leave the block out to inherit whatever the server configures. Note that IIS locks anonymousAuthentication and basicAuthentication at the server level by default, and they have to be unlocked before a site can override them",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem:        &schema.Resource{Schema: authenticationBlockSchema},
	}
}

func applyAuthentication(client *agent.Client, d *schema.ResourceData, site string, path string) error {
	desired, hadPrevious := blockChange(d, webSiteSchema.AuthenticationSchema.Key)
	if len(desired) == 0 {
		if hadPrevious {
			return client.ResetAuthentication(site, path)
		}
		return nil
	}

	block := desired[0].(map[string]interface{})
	authentication := agent.Authentication{
		Site: site,
		Path: path,
		Anonymous: agent.AnonymousAuthentication{
			Enabled: authenticationBlockSchema[webSiteSchema.AuthenticationSchema.AnonymousKey].
				Elem.(*schema.Resource).Schema[webSiteSchema.AuthenticationSchema.Anonymous.Enabled].Default.(bool),
		},
	}

	if anonymous := firstBlock(block[webSiteSchema.AuthenticationSchema.AnonymousKey]); anonymous != nil {
		authentication.Anonymous = agent.AnonymousAuthentication{
			Enabled:  anonymous[webSiteSchema.AuthenticationSchema.Anonymous.Enabled].(bool),
			Username: anonymous[webSiteSchema.AuthenticationSchema.Anonymous.Username].(string),
			Password: anonymous[webSiteSchema.AuthenticationSchema.Anonymous.Password].(string),
		}
	}
	if windows := firstBlock(block[webSiteSchema.AuthenticationSchema.WindowsKey]); windows != nil {
		authentication.Windows = agent.WindowsAuthentication{
			Enabled: windows[webSiteSchema.AuthenticationSchema.Windows.Enabled].(bool),
		}
	}
	if basic := firstBlock(block[webSiteSchema.AuthenticationSchema.BasicKey]); basic != nil {
		authentication.Basic = agent.BasicAuthentication{
			Enabled:            basic[webSiteSchema.AuthenticationSchema.Basic.Enabled].(bool),
			DefaultLogonDomain: basic[webSiteSchema.AuthenticationSchema.Basic.DefaultLogonDomain].(string),
			Realm:              basic[webSiteSchema.AuthenticationSchema.Basic.Realm].(string),
		}
	}

	return client.SetAuthentication(authentication)
}

func readAuthentication(client *agent.Client, d *schema.ResourceData, site string, path string, adopt bool) error {
	if !isManaged(d, webSiteSchema.AuthenticationSchema.Key) && !adopt {
		return nil
	}

	authentication, err := client.GetAuthentication(site, path)
	if err != nil {
		return err
	}

	return d.Set(webSiteSchema.AuthenticationSchema.Key, []interface{}{
		map[string]interface{}{
			webSiteSchema.AuthenticationSchema.AnonymousKey: []interface{}{
				map[string]interface{}{
					webSiteSchema.AuthenticationSchema.Anonymous.Enabled:  authentication.Anonymous.Enabled,
					webSiteSchema.AuthenticationSchema.Anonymous.Username: authentication.Anonymous.Username,
					webSiteSchema.AuthenticationSchema.Anonymous.Password: authentication.Anonymous.Password,
				},
			},
			webSiteSchema.AuthenticationSchema.WindowsKey: []interface{}{
				map[string]interface{}{
					webSiteSchema.AuthenticationSchema.Windows.Enabled: authentication.Windows.Enabled,
				},
			},
			webSiteSchema.AuthenticationSchema.BasicKey: []interface{}{
				map[string]interface{}{
					webSiteSchema.AuthenticationSchema.Basic.Enabled:            authentication.Basic.Enabled,
					webSiteSchema.AuthenticationSchema.Basic.DefaultLogonDomain: authentication.Basic.DefaultLogonDomain,
					webSiteSchema.AuthenticationSchema.Basic.Realm:              authentication.Basic.Realm,
				},
			},
		},
	})
}
