package iis

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceDefaultDocument() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDefaultDocumentCreate,
		ReadContext:   resourceDefaultDocumentRead,
		DeleteContext: resourceDefaultDocumentDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importDefaultDocumentState,
		},
		Schema: map[string]*schema.Schema{
			defaultDocumentSchema.Id: {
				Description: "An unique identifier for this default document entry",
				Type:        schema.TypeString,
				Computed:    true,
			},
			defaultDocumentSchema.Site: {
				Description: "The web site under which this default document entry applies",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			defaultDocumentSchema.Path: {
				Description: "The application or virtual path under which this default document entry applies. Use '/' for the site root",
				Type:        schema.TypeString,
				Optional:    true,
				ForceNew:    true,
				Default:     "/",
			},
			defaultDocumentSchema.Value: {
				Description: "The file name (e.g. 'index.html') to add to the list of default documents. Entries are appended to the end of the ordered list maintained by IIS",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
		},
	}
}

func resourceDefaultDocumentCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	defaultDocumentRequest := mapToDefaultDocument(d)
	defaultDocument, err := client.CreateDefaultDocument(defaultDocumentRequest)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(defaultDocument.Id)
	return nil
}

func resourceDefaultDocumentRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(defaultDocumentSchema.Site).(string)
	path := d.Get(defaultDocumentSchema.Path).(string)
	value := d.Get(defaultDocumentSchema.Value).(string)
	defaultDocument, err := client.GetDefaultDocument(site, path, value)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapDefaultDocumentToResourceData(*defaultDocument, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceDefaultDocumentDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	site := d.Get(defaultDocumentSchema.Site).(string)
	path := d.Get(defaultDocumentSchema.Path).(string)
	value := d.Get(defaultDocumentSchema.Value).(string)
	err := client.DeleteDefaultDocument(site, path, value)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importDefaultDocumentState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	id := d.Id()
	parts := strings.Split(id, "_")
	if len(parts) < 3 {
		return nil, errors.New("provided id is invalid, please provide the id in the following format: '{web_site_name}_{path}_{value}'")
	}

	site := parts[0]
	value := parts[len(parts)-1]
	path := strings.Join(parts[1:len(parts)-1], "_")

	defaultDocument, err := client.GetDefaultDocument(site, path, value)
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapDefaultDocumentToResourceData(*defaultDocument, d); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapDefaultDocumentToResourceData(defaultDocument agent.DefaultDocument, d *schema.ResourceData) error {
	var err error
	d.SetId(defaultDocument.Id)
	if err = d.Set(defaultDocumentSchema.Site, defaultDocument.Site); err != nil {
		return err
	}
	if err = d.Set(defaultDocumentSchema.Path, defaultDocument.Path); err != nil {
		return err
	}
	err = d.Set(defaultDocumentSchema.Value, defaultDocument.Value)
	return err
}

func mapToDefaultDocument(d *schema.ResourceData) agent.DefaultDocument {
	return agent.DefaultDocument{
		Site:  d.Get(defaultDocumentSchema.Site).(string),
		Path:  d.Get(defaultDocumentSchema.Path).(string),
		Value: d.Get(defaultDocumentSchema.Value).(string),
	}
}
