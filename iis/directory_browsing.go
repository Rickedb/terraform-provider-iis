package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// Directory browsing decides whether IIS answers a request for a directory
// with a listing of its contents. IIS keeps the setting per location, so the
// block belongs to whichever resource owns the location.

var directoryBrowsingBlockSchema = map[string]*schema.Schema{
	webSiteSchema.DirectoryBrowsingSchema.Enabled: {
		Description: "Whether directory browsing is enabled for the site",
		Type:        schema.TypeBool,
		Required:    true,
	},
}

func directoryBrowsingBlock() *schema.Schema {
	return &schema.Schema{
		Description: "Configures directory browsing for the site root. Leave the block out to inherit whatever the server configures",
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    1,
		Elem:        &schema.Resource{Schema: directoryBrowsingBlockSchema},
	}
}

func applyDirectoryBrowsing(client *agent.Client, d *schema.ResourceData, site string, path string) error {
	desired, hadPrevious := blockChange(d, webSiteSchema.DirectoryBrowsingSchema.Key)
	if len(desired) == 0 {
		if hadPrevious {
			return client.ResetDirectoryBrowsing(site, path)
		}
		return nil
	}

	block := desired[0].(map[string]interface{})
	return client.SetDirectoryBrowsing(agent.DirectoryBrowsing{
		Site:    site,
		Path:    path,
		Enabled: block[webSiteSchema.DirectoryBrowsingSchema.Enabled].(bool),
	})
}

func readDirectoryBrowsing(client *agent.Client, d *schema.ResourceData, site string, path string, adopt bool) error {
	if !isManaged(d, webSiteSchema.DirectoryBrowsingSchema.Key) && !adopt {
		return nil
	}

	directoryBrowsing, err := client.GetDirectoryBrowsing(site, path)
	if err != nil {
		return err
	}

	return d.Set(webSiteSchema.DirectoryBrowsingSchema.Key, []interface{}{
		map[string]interface{}{
			webSiteSchema.DirectoryBrowsingSchema.Enabled: directoryBrowsing.Enabled,
		},
	})
}
