package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// Default documents are the ordered list of files IIS serves for a request
// that does not name one. IIS keeps the list per location - the server, and a
// site, application or URL below it - so the block belongs to whichever
// resource owns the location, and everything here takes that location as a
// site and a path.

var defaultDocumentBlockSchema = map[string]*schema.Schema{
	defaultDocumentSchema.Value: {
		Description: "The file name (e.g. 'index.html') to serve when a request does not name one",
		Type:        schema.TypeString,
		Required:    true,
	},
}

// defaultDocumentBlock is the nested block, for merging into the schema of a
// resource that owns a configuration location.
func defaultDocumentBlock() *schema.Schema {
	return &schema.Schema{
		Description: "A default document served for requests that do not name a file. Repeat the block to declare several; the order given is the order IIS tries them, ahead of any inherited from a parent. Declaring none leaves the inherited list alone",
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Resource{Schema: defaultDocumentBlockSchema},
	}
}

// applyDefaultDocument writes the default documents declared for the given
// location, leaving the ones it inherits alone.
//
// A configuration that says nothing about them leaves the location untouched
// rather than emptying it - except when the blocks were there a moment ago,
// which is a practitioner removing them and does mean "take these away".
func applyDefaultDocument(client *agent.Client, d *schema.ResourceData, site string, path string) error {
	desired, hadPrevious := blockChange(d, defaultDocumentSchema.Key)
	if len(desired) == 0 && !hadPrevious {
		return nil
	}

	values := make([]string, 0, len(desired))
	for _, entry := range desired {
		block := entry.(map[string]interface{})
		values = append(values, block[defaultDocumentSchema.Value].(string))
	}

	return client.SetDefaultDocuments(site, path, values)
}

// readDefaultDocument refreshes the default documents of the given location
// into state.
//
// Only blocks the configuration already manages are refreshed: the location
// reads back a list whether or not it declares one, so refreshing regardless
// would put entries in state that the configuration never asked for, and every
// plan would then offer to take them away again. Import is the exception, and
// passes adoptLocal: there is no prior state to say what is managed, so it
// takes what the location declares locally.
func readDefaultDocument(client *agent.Client, d *schema.ResourceData, site string, path string, adoptLocal bool) error {
	managed := isManaged(d, defaultDocumentSchema.Key)
	if !managed && !adoptLocal {
		return nil
	}

	values, err := client.ListDefaultDocuments(site, path)
	if err != nil {
		return err
	}

	// On import, a location that declares no default documents of its own
	// should come back without the block at all rather than with an empty one.
	if !managed && len(values) == 0 {
		return nil
	}

	documents := make([]interface{}, 0, len(values))
	for _, value := range values {
		documents = append(documents, map[string]interface{}{
			defaultDocumentSchema.Value: value,
		})
	}

	return d.Set(defaultDocumentSchema.Key, documents)
}
