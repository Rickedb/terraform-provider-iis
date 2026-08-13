package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func dataSourceFtpSite() *schema.Resource {
	return &schema.Resource{
		Description: "Reads an FTP site that already exists on the host",
		ReadContext: dataSourceFtpSiteRead,
		Schema:      ftpSiteDataSourceSchema(),
	}
}

// ftpSiteDataSourceSchema is the resource schema with every attribute turned
// computed and the name left as the only input.
//
// It is derived rather than restated so the two cannot drift apart: the read
// below fills state through the same mapFtpSiteToResourceData the resource
// uses, and an attribute the schema forgot fails the read outright.
func ftpSiteDataSourceSchema() map[string]*schema.Schema {
	dataSourceSchema := computedSchema(ftpSiteResourceSchema())
	dataSourceSchema[ftpSiteSchema.Name] = &schema.Schema{
		Description: "An unique name for the associated site",
		Type:        schema.TypeString,
		Required:    true,
	}

	return dataSourceSchema
}

func dataSourceFtpSiteRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	ftpSite, err := client.GetFtpSite(d.Get(ftpSiteSchema.Name).(string))
	if err != nil {
		return diag.FromErr(err)
	}

	if err = mapFtpSiteToResourceData(*ftpSite, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	// The authorization rules are not part of the site element, so they are
	// read separately. A data source has no prior state saying what is managed,
	// so it takes whatever the site declares locally.
	if err = readFtpAuthorization(client, d, true); err != nil {
		return diag.FromErr(err)
	}

	return nil
}
