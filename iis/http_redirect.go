package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// HTTP redirection sends every request for a location somewhere else. IIS
// keeps the setting per location, so the block belongs to whichever resource
// owns the location.

var httpRedirectBlockSchema = map[string]*schema.Schema{
	webSiteSchema.HttpRedirectSchema.Enabled: {
		Description: "Whether requests are redirected to the configured destination",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HttpRedirectSchema.Destination: {
		Description: "The destination URL to which requests will be redirected",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	webSiteSchema.HttpRedirectSchema.ExactDestination: {
		Description: "Whether requests are redirected to the exact destination instead of relative to the destination",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HttpRedirectSchema.ChildOnly: {
		Description: "Whether redirection only applies to requests to content within the directory, and not to the content itself",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	webSiteSchema.HttpRedirectSchema.HttpResponseCode: {
		Description:      "The HTTP status code returned for the redirect (301, 302, 307, 308)",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          302,
		ValidateDiagFunc: validateAllowedIntValues([]int{301, 302, 307, 308}),
	},
}

func httpRedirectBlock() *schema.Schema {
	return &schema.Schema{
		Description: "Configures HTTP redirection for the site root. Leave the block out to inherit whatever the server configures",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem:        &schema.Resource{Schema: httpRedirectBlockSchema},
	}
}

func applyHttpRedirect(client *agent.Client, d *schema.ResourceData, site string, path string) error {
	desired, hadPrevious := blockChange(d, webSiteSchema.HttpRedirectSchema.Key)
	if len(desired) == 0 {
		if hadPrevious {
			return client.ResetHttpRedirect(site, path)
		}
		return nil
	}

	block := desired[0].(map[string]interface{})
	return client.SetHttpRedirect(agent.HttpRedirect{
		Site:             site,
		Path:             path,
		Enabled:          block[webSiteSchema.HttpRedirectSchema.Enabled].(bool),
		Destination:      block[webSiteSchema.HttpRedirectSchema.Destination].(string),
		ExactDestination: block[webSiteSchema.HttpRedirectSchema.ExactDestination].(bool),
		ChildOnly:        block[webSiteSchema.HttpRedirectSchema.ChildOnly].(bool),
		HttpResponseCode: agent.HttpResponseCode(block[webSiteSchema.HttpRedirectSchema.HttpResponseCode].(int)),
	})
}

func readHttpRedirect(client *agent.Client, d *schema.ResourceData, site string, path string, adopt bool) error {
	if !isManaged(d, webSiteSchema.HttpRedirectSchema.Key) && !adopt {
		return nil
	}

	httpRedirect, err := client.GetHttpRedirect(site, path)
	if err != nil {
		return err
	}

	return d.Set(webSiteSchema.HttpRedirectSchema.Key, []interface{}{
		map[string]interface{}{
			webSiteSchema.HttpRedirectSchema.Enabled:          httpRedirect.Enabled,
			webSiteSchema.HttpRedirectSchema.Destination:      httpRedirect.Destination,
			webSiteSchema.HttpRedirectSchema.ExactDestination: httpRedirect.ExactDestination,
			webSiteSchema.HttpRedirectSchema.ChildOnly:        httpRedirect.ChildOnly,
			webSiteSchema.HttpRedirectSchema.HttpResponseCode: int(httpRedirect.HttpResponseCode),
		},
	})
}
