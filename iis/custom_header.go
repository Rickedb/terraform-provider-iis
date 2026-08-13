package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// Custom headers are added to every response from a location. IIS keeps them
// as a collection per location, and identifies each entry by its name alone -
// order carries no meaning, hence the set rather than a list.

var customHeaderBlockSchema = map[string]*schema.Schema{
	webSiteSchema.CustomHeaderSchema.Name: {
		Description: "The name of the HTTP response header",
		Type:        schema.TypeString,
		Required:    true,
	},
	webSiteSchema.CustomHeaderSchema.Value: {
		Description: "The value of the HTTP response header",
		Type:        schema.TypeString,
		Required:    true,
	},
}

func customHeaderBlock() *schema.Schema {
	return &schema.Schema{
		Description: "A custom HTTP response header added to responses from the site. Repeat the block to declare several. Declaring none leaves the inherited headers alone",
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Resource{Schema: customHeaderBlockSchema},
	}
}

func applyCustomHeader(client *agent.Client, d *schema.ResourceData, site string, path string) error {
	desired, hadPrevious := blockChange(d, webSiteSchema.CustomHeaderSchema.Key)
	if len(desired) == 0 && !hadPrevious {
		return nil
	}

	headers := make([]agent.CustomHeader, 0, len(desired))
	for _, entry := range desired {
		block := entry.(map[string]interface{})
		headers = append(headers, agent.CustomHeader{
			Site:  site,
			Path:  path,
			Name:  block[webSiteSchema.CustomHeaderSchema.Name].(string),
			Value: block[webSiteSchema.CustomHeaderSchema.Value].(string),
		})
	}

	return client.SetCustomHeaders(site, path, headers)
}

func readCustomHeader(client *agent.Client, d *schema.ResourceData, site string, path string, adoptLocal bool) error {
	managed := isManaged(d, webSiteSchema.CustomHeaderSchema.Key)
	if !managed && !adoptLocal {
		return nil
	}

	current, err := client.ListCustomHeaders(site, path)
	if err != nil {
		return err
	}

	if !managed && len(current) == 0 {
		return nil
	}

	headers := make([]interface{}, 0, len(current))
	for _, header := range current {
		headers = append(headers, map[string]interface{}{
			webSiteSchema.CustomHeaderSchema.Name:  header.Name,
			webSiteSchema.CustomHeaderSchema.Value: header.Value,
		})
	}

	return d.Set(webSiteSchema.CustomHeaderSchema.Key, headers)
}
