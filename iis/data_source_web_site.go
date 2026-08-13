package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func dataSourceWebSite() *schema.Resource {
	return &schema.Resource{
		Description: "Reads a web site that already exists on the host",
		ReadContext: dataSourceWebSiteRead,
		Schema:      webSiteDataSourceSchema(),
	}
}

// webSiteDataSourceSchema is the resource schema with every attribute turned
// computed and the name left as the only input.
//
// It is derived rather than restated so the two cannot drift apart: the read
// below fills state through the same mapWebSiteToResourceData the resource
// uses, and an attribute the schema forgot fails the read outright.
func webSiteDataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := computedSchema(webSiteResourceSchema())
	dataSourceSchema[webSiteSchema.Name] = &schema.Schema{
		Description: "An unique name for the associated site",
		Type:        schema.TypeString,
		Required:    true,
	}

	return dataSourceSchema
}

func dataSourceWebSiteRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	name := d.Get(webSiteSchema.Name).(string)
	webSite, err := client.GetWebSite(name)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = mapWebSiteToResourceData(*webSite, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}
