package iis

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

// FTP authorization rules say who may reach a site's content and what they may
// do with it. IIS keeps them as an ordered collection per site, and a rule is
// identified by nothing but its own contents - so the block is a list, written
// in the order it is declared, rather than a set.
//
// Unlike the other configuration sections this provider writes, the FTP
// authorization section is locked at the server level by default, so it is
// written into a <location> tag of applicationHost.config instead of into the
// site's web.config. That happens in the agent; from here it is one collection
// like any other.

var ftpAuthorizationBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.AuthorizationSchema.AccessType: {
		Description:      "Whether the rule grants the listed users and roles access to the site, or takes it away from them",
		Type:             schema.TypeString,
		Optional:         true,
		Default:          agent.FtpAccessAllow,
		ValidateDiagFunc: validateAllowedValues([]string{agent.FtpAccessAllow, agent.FtpAccessDeny}),
	},
	ftpSiteSchema.AuthorizationSchema.Users: {
		Description: "The user names the rule applies to. '*' stands for all users, and '?' for anonymous ones",
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	},
	ftpSiteSchema.AuthorizationSchema.Roles: {
		Description: "The Windows groups the rule applies to",
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	},
	ftpSiteSchema.AuthorizationSchema.Permissions: {
		Description: "What the rule grants or denies: reading the site's content, writing to it, or both",
		Type:        schema.TypeSet,
		Optional:    true,
		Elem: &schema.Schema{
			Type:             schema.TypeString,
			ValidateDiagFunc: validateAllowedValues([]string{agent.FtpPermissionRead, agent.FtpPermissionWrite}),
		},
	},
}

func ftpAuthorizationBlock() *schema.Schema {
	return &schema.Schema{
		Description: "An FTP authorization rule for the site. Repeat the block to declare several, in the order IIS should store them. Declaring none leaves the site's rules alone - which, on a site that has never had any, means nobody can reach its content",
		Type:        schema.TypeList,
		Optional:    true,
		Elem:        &schema.Resource{Schema: ftpAuthorizationBlockSchema},
	}
}

func applyFtpAuthorization(client *agent.Client, d *schema.ResourceData) error {
	desired, hadPrevious := blockChange(d, ftpSiteSchema.AuthorizationSchema.Key)
	if len(desired) == 0 && !hadPrevious {
		return nil
	}

	keys := ftpSiteSchema.AuthorizationSchema
	rules := make([]agent.FtpAuthorizationRule, 0, len(desired))
	for _, entry := range desired {
		block := entry.(map[string]interface{})
		rules = append(rules, agent.FtpAuthorizationRule{
			AccessType:  block[keys.AccessType].(string),
			Users:       blockStrings(block, keys.Users),
			Roles:       blockStrings(block, keys.Roles),
			Permissions: blockStrings(block, keys.Permissions),
		})
	}

	return client.SetFtpAuthorizationRules(d.Get(ftpSiteSchema.Name).(string), rules)
}

func readFtpAuthorization(client *agent.Client, d *schema.ResourceData, adoptLocal bool) error {
	managed := isManaged(d, ftpSiteSchema.AuthorizationSchema.Key)
	if !managed && !adoptLocal {
		return nil
	}

	current, err := client.ListFtpAuthorizationRules(d.Get(ftpSiteSchema.Name).(string))
	if err != nil {
		return err
	}

	if !managed && len(current) == 0 {
		return nil
	}

	keys := ftpSiteSchema.AuthorizationSchema
	rules := make([]interface{}, 0, len(current))
	for _, rule := range current {
		rules = append(rules, map[string]interface{}{
			keys.AccessType:  rule.AccessType,
			keys.Users:       rule.Users,
			keys.Roles:       rule.Roles,
			keys.Permissions: rule.Permissions,
		})
	}

	return d.Set(keys.Key, rules)
}
