package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func resourceFtpSite() *schema.Resource {
	return &schema.Resource{
		Description:   "A site served over FTP, with its own bindings, SSL policy, authentication and authorization rules",
		CreateContext: resourceFtpSiteCreate,
		ReadContext:   resourceFtpSiteRead,
		UpdateContext: resourceFtpSiteUpdate,
		DeleteContext: resourceFtpSiteDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importFtpSiteState,
		},
		Schema: ftpSiteResourceSchema(),
	}
}

// ftpSiteResourceSchema is the site's own attributes plus the blocks
// describing its <ftpServer> element.
//
// Everything except `authorization` is Optional *and* Computed, for the reason
// iis_web_site's hsts and trace_failed_requests_logging blocks are: an FTP site
// always has an SSL policy, an authentication section, connection limits and so
// on, configured or not, and reading the site back writes all of them into
// state. Marking them computed keeps what was read in place when the
// configuration says nothing, instead of every plan offering to take it away.
//
// `authorization` is the exception: the rules are a collection IIS stores in a
// <location> tag of its own, and a site that declares none simply has none. It
// is Optional and not Computed so that a site that says nothing about
// authorization is left alone rather than having its rules asserted away.
func ftpSiteResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		ftpSiteSchema.Id: {
			Description: "An unique numeric identifier for the site. This identifier is used in directory names for log files and trace files",
			Type:        schema.TypeString,
			Computed:    true,
		},
		ftpSiteSchema.State: {
			Description: "The current state of the site",
			Type:        schema.TypeString,
			Computed:    true,
		},
		ftpSiteSchema.Name: {
			Description: "An unique name for the associated site",
			Type:        schema.TypeString,
			Required:    true,
			ForceNew:    true,
		},
		ftpSiteSchema.PhysicalPath: {
			Description:      "Physical path to the content served by the FTP site. It is created on the host when it does not exist yet",
			Type:             schema.TypeString,
			Required:         true,
			ValidateDiagFunc: isValidPath(true),
		},
		ftpSiteSchema.Username: {
			Description: "Username for the user identity that should be impersonated when accessing the physical path",
			Type:        schema.TypeString,
			Optional:    true,
			Default:     "",
		},
		ftpSiteSchema.Password: {
			Description: "Password for the user identity that should be impersonated when accessing the physical path",
			Type:        schema.TypeString,
			Optional:    true,
			Sensitive:   true,
			Default:     "",
		},
		ftpSiteSchema.ServerAutoStart: {
			Description: "Whether the FTP site is started automatically when the FTP service starts",
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
		},
		ftpSiteSchema.AllowUtf8: {
			Description: "Whether file and directory names are exchanged with clients as UTF-8",
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
		},
		ftpSiteSchema.BindingSchema.Key: {
			Description: "An FTP binding is a combination of IP address, port and host name the FTP service listens on for this site",
			Type:        schema.TypeSet,
			Optional:    true,
			Computed:    true,
			MinItems:    1,
			Elem: &schema.Resource{
				Schema: ftpBindingBlockSchema,
			},
		},
		ftpSiteSchema.SslSchema.Key: {
			Description: "Configures FTP over SSL (FTPS) for the site",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpSslBlockSchema,
			},
		},
		ftpSiteSchema.AuthenticationSchema.Key: {
			Description: "Configures how the FTP service authenticates clients connecting to the site",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpAuthenticationBlockSchema,
			},
		},
		ftpSiteSchema.UserIsolationSchema.Key: {
			Description: "Configures which directory a user starts in, and whether they are confined to it",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpUserIsolationBlockSchema,
			},
		},
		ftpSiteSchema.ConnectionsSchema.Key: {
			Description: "Configures the connection limits and timeouts of the site",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpConnectionsBlockSchema,
			},
		},
		ftpSiteSchema.MessagesSchema.Key: {
			Description: "Configures the messages the site sends to a client as it connects, authenticates and disconnects",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpMessagesBlockSchema,
			},
		},
		ftpSiteSchema.FileHandlingSchema.Key: {
			Description: "Configures how the site handles partial uploads, renames and files still being written",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpFileHandlingBlockSchema,
			},
		},
		ftpSiteSchema.FirewallSupportSchema.Key: {
			Description: "Configures the address the site reports to clients for passive mode data connections",
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			MaxItems:    1,
			Elem: &schema.Resource{
				Schema: ftpFirewallSupportBlockSchema,
			},
		},
		ftpSiteSchema.AuthorizationSchema.Key: ftpAuthorizationBlock(),
	}
}

var ftpBindingBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.BindingSchema.Ip: {
		Description: "An IP address that clients can use to reach this site",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "*",
	},
	ftpSiteSchema.BindingSchema.Port: {
		Description:      "The port the FTP service listens on for requests made to this site",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          21,
		ValidateDiagFunc: isInBetweenValues(1, 65535),
	},
	ftpSiteSchema.BindingSchema.HostHeader: {
		Description: "A host name clients must connect with to reach this site, so that several sites can share one IP address and port. Clients have to support virtual host names to use it",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
}

// The defaults below are IIS's own, so that a block the configuration leaves
// out is written back exactly as the server already has it.
var ftpSslBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.SslSchema.ControlChannelPolicy: {
		Description:      "Whether SSL is required on the control channel, where credentials and commands are exchanged",
		Type:             schema.TypeString,
		Optional:         true,
		Default:          "SslRequire",
		ValidateDiagFunc: validateAllowedValues([]string{"SslAllow", "SslRequire", "SslRequireCredentialsOnly"}),
	},
	ftpSiteSchema.SslSchema.DataChannelPolicy: {
		Description:      "Whether SSL is required on the data channel, where file contents and directory listings are transferred",
		Type:             schema.TypeString,
		Optional:         true,
		Default:          "SslRequire",
		ValidateDiagFunc: validateAllowedValues([]string{"SslAllow", "SslRequire", "SslDeny"}),
	},
	ftpSiteSchema.SslSchema.CertificateThumbprint: {
		Description: "The thumbprint of the certificate, in the certificate store specified by certificate_store_name, the site presents to clients. Required by any policy other than allowing plain FTP",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	ftpSiteSchema.SslSchema.CertificateStoreName: {
		Description: "The name of the certificate store where the certificate referenced by certificate_thumbprint is located",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "MY",
	},
	ftpSiteSchema.SslSchema.RequireSsl128: {
		Description: "Whether clients have to negotiate 128-bit SSL",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
}

var ftpAuthenticationBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.AuthenticationSchema.AnonymousKey: {
		Description: "Lets clients connect without credentials, as the configured anonymous user",
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				ftpSiteSchema.AuthenticationSchema.Anonymous.Enabled: {
					Description: "Whether anonymous authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
				},
				ftpSiteSchema.AuthenticationSchema.Anonymous.Username: {
					Description: "The Windows account anonymous clients are mapped onto",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "IUSR",
				},
				ftpSiteSchema.AuthenticationSchema.Anonymous.Password: {
					Description: "The password of the account anonymous clients are mapped onto",
					Type:        schema.TypeString,
					Optional:    true,
					Sensitive:   true,
					Default:     "",
				},
				ftpSiteSchema.AuthenticationSchema.Anonymous.DefaultLogonDomain: {
					Description: "The domain the anonymous account is looked up in when its name carries none",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
				},
				ftpSiteSchema.AuthenticationSchema.Anonymous.LogonMethod: {
					Description:      "How the anonymous account is logged on",
					Type:             schema.TypeString,
					Optional:         true,
					Default:          "ClearText",
					ValidateDiagFunc: validateAllowedValues(ftpLogonMethods),
				},
			},
		},
	},
	ftpSiteSchema.AuthenticationSchema.BasicKey: {
		Description: "Authenticates clients against Windows accounts with the credentials they send. FTP transmits them in the clear, so pair this with an SSL policy that requires encryption on the control channel",
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				ftpSiteSchema.AuthenticationSchema.Basic.Enabled: {
					Description: "Whether basic authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
				},
				ftpSiteSchema.AuthenticationSchema.Basic.DefaultLogonDomain: {
					Description: "The domain a user name that carries none is looked up in",
					Type:        schema.TypeString,
					Optional:    true,
					Default:     "",
				},
				ftpSiteSchema.AuthenticationSchema.Basic.LogonMethod: {
					Description:      "How the authenticated account is logged on",
					Type:             schema.TypeString,
					Optional:         true,
					Default:          "ClearText",
					ValidateDiagFunc: validateAllowedValues(ftpLogonMethods),
				},
			},
		},
	},
	ftpSiteSchema.AuthenticationSchema.ClientCertificateKey: {
		Description: "Authenticates clients by the certificate they present on the SSL control channel",
		Type:        schema.TypeList,
		Optional:    true,
		Computed:    true,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				ftpSiteSchema.AuthenticationSchema.ClientCertificate.Enabled: {
					Description: "Whether client certificate authentication is enabled",
					Type:        schema.TypeBool,
					Optional:    true,
					Default:     false,
				},
			},
		},
	},
}

// ftpLogonMethods is how IIS logs the account on once it has authenticated it.
// The names are IIS's own.
var ftpLogonMethods = []string{"Interactive", "Batch", "Network", "ClearText"}

var ftpUserIsolationBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.UserIsolationSchema.Mode: {
		Description: "Which directory a user starts in: 'None' puts everyone in the site root, 'StartInUsersDirectory' starts them in a directory named after them but lets them navigate out of it, and the 'Isolate' modes confine them to it. The 'ActiveDirectory' and 'Custom' modes IIS also supports need configuration this provider does not manage yet",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "None",
		ValidateDiagFunc: validateAllowedValues([]string{
			"None", "StartInUsersDirectory", "IsolateAllDirectories", "IsolateRootDirectoryOnly",
		}),
	},
}

var ftpConnectionsBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.ConnectionsSchema.MaxConnections: {
		Description:      "The maximum number of simultaneous connections to the site",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          4294967295,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.ControlChannelTimeout: {
		Description:      "How many seconds an authenticated connection may stay idle on the control channel before it is dropped",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          120,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.DataChannelTimeout: {
		Description:      "How many seconds a data channel may stay idle before it is dropped",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          30,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.UnauthenticatedTimeout: {
		Description:      "How many seconds a connection that has not authenticated yet is given before it is dropped",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          30,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.MinBytesPerSecond: {
		Description:      "The transfer rate, in bytes per second, below which a connection is considered stalled and dropped",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          240,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.MaxBandwidth: {
		Description:      "The bandwidth, in bytes per second, the site may use across all its connections",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          4294967295,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
	ftpSiteSchema.ConnectionsSchema.ResetOnMaxConnections: {
		Description: "Whether a connection arriving once max_connections is reached is reset outright instead of being refused politely",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	ftpSiteSchema.ConnectionsSchema.ServerListenBacklog: {
		Description:      "How many connections may queue up waiting to be accepted",
		Type:             schema.TypeInt,
		Optional:         true,
		Default:          60,
		ValidateDiagFunc: greaterOrEqualThan(0),
	},
}

var ftpMessagesBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.MessagesSchema.Banner: {
		Description: "Sent to a client before it has identified itself",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	ftpSiteSchema.MessagesSchema.Greeting: {
		Description: "Sent to a client once it has authenticated",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	ftpSiteSchema.MessagesSchema.Exit: {
		Description: "Sent to a client as it disconnects",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	ftpSiteSchema.MessagesSchema.MaxClients: {
		Description: "Sent to a client refused because the site is already at max_connections",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
	ftpSiteSchema.MessagesSchema.SuppressDefaultBanner: {
		Description: "Whether the default banner naming the IIS version is withheld from clients",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	ftpSiteSchema.MessagesSchema.AllowLocalDetailedErrors: {
		Description: "Whether detailed error messages are sent to clients connecting from the server itself",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     true,
	},
	ftpSiteSchema.MessagesSchema.ExpandVariables: {
		Description: "Whether the variables IIS supports in these messages, such as %UserName%, are expanded before they are sent",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
}

var ftpFileHandlingBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.FileHandlingSchema.KeepPartialUploads: {
		Description: "Whether a partial file is kept when an upload is interrupted, instead of being discarded",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	ftpSiteSchema.FileHandlingSchema.AllowReplaceOnRename: {
		Description: "Whether renaming a file over an existing one replaces it",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
	ftpSiteSchema.FileHandlingSchema.AllowReadUploadsInProgress: {
		Description: "Whether a file may be downloaded while it is still being uploaded",
		Type:        schema.TypeBool,
		Optional:    true,
		Default:     false,
	},
}

var ftpFirewallSupportBlockSchema = map[string]*schema.Schema{
	ftpSiteSchema.FirewallSupportSchema.ExternalIp4Address: {
		Description: "The address the site reports to clients for passive mode data connections. Set it to the firewall's external address when the site is behind NAT, so that clients connect back to the firewall rather than to the server's own address",
		Type:        schema.TypeString,
		Optional:    true,
		Default:     "",
	},
}

func resourceFtpSiteCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	ftpSite, err := client.CreateFtpSite(mapToFtpSite(d))
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	d.SetId(ftpSite.Id)
	d.Set(ftpSiteSchema.State, ftpSite.State)

	// The authorization rules are addressed by site name, so they can only be
	// written once the site exists.
	if err := applyFtpAuthorization(client, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFtpSiteRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	name := d.Get(ftpSiteSchema.Name).(string)
	ftpSite, err := client.GetFtpSite(name)
	if err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = mapFtpSiteToResourceData(*ftpSite, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	if err = readFtpAuthorization(client, d, false); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFtpSiteUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	if err := client.UpdateFtpSite(mapToFtpSite(d)); err != nil {
		return diag.FromErr(err)
	}

	if err := applyFtpAuthorization(client, d); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceFtpSiteDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)

	if err := client.DeleteFtpSite(d.Get(ftpSiteSchema.Name).(string)); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}

func importFtpSiteState(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*agent.Client)
	ftpSite, err := client.GetFtpSite(d.Id())
	if err != nil {
		d.SetId("")
		return nil, err
	}

	if err = mapFtpSiteToResourceData(*ftpSite, d); err != nil {
		return nil, err
	}

	// No prior state says whether this site's authorization rules are managed,
	// so import takes the ones it declares locally.
	if err = readFtpAuthorization(client, d, true); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{d}, nil
}

func mapFtpSiteToResourceData(ftpSite agent.FtpSite, d *schema.ResourceData) error {
	d.SetId(ftpSite.Id)

	for key, value := range map[string]interface{}{
		ftpSiteSchema.Name:            ftpSite.Name,
		ftpSiteSchema.State:           ftpSite.State,
		ftpSiteSchema.PhysicalPath:    ftpSite.PhysicalPath,
		ftpSiteSchema.Username:        ftpSite.Username,
		ftpSiteSchema.Password:        ftpSite.Password,
		ftpSiteSchema.ServerAutoStart: ftpSite.ServerAutoStart,
		ftpSiteSchema.AllowUtf8:       ftpSite.AllowUtf8,
	} {
		if err := d.Set(key, value); err != nil {
			return err
		}
	}

	bindings := make([]interface{}, 0, len(ftpSite.Bindings))
	for _, binding := range ftpSite.Bindings {
		bindings = append(bindings, map[string]interface{}{
			ftpSiteSchema.BindingSchema.Ip:         binding.Ip,
			ftpSiteSchema.BindingSchema.Port:       binding.Port,
			ftpSiteSchema.BindingSchema.HostHeader: binding.HostHeader,
		})
	}
	if err := d.Set(ftpSiteSchema.BindingSchema.Key, bindings); err != nil {
		return err
	}

	sslKeys := ftpSiteSchema.SslSchema
	ssl := map[string]interface{}{
		sslKeys.ControlChannelPolicy:  ftpSite.Ssl.ControlChannelPolicy,
		sslKeys.DataChannelPolicy:     ftpSite.Ssl.DataChannelPolicy,
		sslKeys.CertificateThumbprint: ftpSite.Ssl.CertificateThumbprint,
		sslKeys.CertificateStoreName:  ftpSite.Ssl.CertificateStoreName,
		sslKeys.RequireSsl128:         ftpSite.Ssl.RequireSsl128,
	}
	if err := d.Set(sslKeys.Key, []interface{}{ssl}); err != nil {
		return err
	}

	authenticationKeys := ftpSiteSchema.AuthenticationSchema
	authentication := map[string]interface{}{
		authenticationKeys.AnonymousKey: []interface{}{map[string]interface{}{
			authenticationKeys.Anonymous.Enabled:            ftpSite.Authentication.Anonymous.Enabled,
			authenticationKeys.Anonymous.Username:           ftpSite.Authentication.Anonymous.Username,
			authenticationKeys.Anonymous.Password:           ftpSite.Authentication.Anonymous.Password,
			authenticationKeys.Anonymous.DefaultLogonDomain: ftpSite.Authentication.Anonymous.DefaultLogonDomain,
			authenticationKeys.Anonymous.LogonMethod:        ftpSite.Authentication.Anonymous.LogonMethod,
		}},
		authenticationKeys.BasicKey: []interface{}{map[string]interface{}{
			authenticationKeys.Basic.Enabled:            ftpSite.Authentication.Basic.Enabled,
			authenticationKeys.Basic.DefaultLogonDomain: ftpSite.Authentication.Basic.DefaultLogonDomain,
			authenticationKeys.Basic.LogonMethod:        ftpSite.Authentication.Basic.LogonMethod,
		}},
		authenticationKeys.ClientCertificateKey: []interface{}{map[string]interface{}{
			authenticationKeys.ClientCertificate.Enabled: ftpSite.Authentication.ClientCertificate.Enabled,
		}},
	}
	if err := d.Set(authenticationKeys.Key, []interface{}{authentication}); err != nil {
		return err
	}

	userIsolationKeys := ftpSiteSchema.UserIsolationSchema
	userIsolation := map[string]interface{}{userIsolationKeys.Mode: ftpSite.UserIsolation.Mode}
	if err := d.Set(userIsolationKeys.Key, []interface{}{userIsolation}); err != nil {
		return err
	}

	connectionKeys := ftpSiteSchema.ConnectionsSchema
	connections := map[string]interface{}{
		connectionKeys.MaxConnections:         ftpSite.Connections.MaxConnections,
		connectionKeys.ControlChannelTimeout:  ftpSite.Connections.ControlChannelTimeout,
		connectionKeys.DataChannelTimeout:     ftpSite.Connections.DataChannelTimeout,
		connectionKeys.UnauthenticatedTimeout: ftpSite.Connections.UnauthenticatedTimeout,
		connectionKeys.MinBytesPerSecond:      ftpSite.Connections.MinBytesPerSecond,
		connectionKeys.MaxBandwidth:           ftpSite.Connections.MaxBandwidth,
		connectionKeys.ResetOnMaxConnections:  ftpSite.Connections.ResetOnMaxConnections,
		connectionKeys.ServerListenBacklog:    ftpSite.Connections.ServerListenBacklog,
	}
	if err := d.Set(connectionKeys.Key, []interface{}{connections}); err != nil {
		return err
	}

	messageKeys := ftpSiteSchema.MessagesSchema
	messages := map[string]interface{}{
		messageKeys.Banner:                   ftpSite.Messages.Banner,
		messageKeys.Greeting:                 ftpSite.Messages.Greeting,
		messageKeys.Exit:                     ftpSite.Messages.Exit,
		messageKeys.MaxClients:               ftpSite.Messages.MaxClients,
		messageKeys.SuppressDefaultBanner:    ftpSite.Messages.SuppressDefaultBanner,
		messageKeys.AllowLocalDetailedErrors: ftpSite.Messages.AllowLocalDetailedErrors,
		messageKeys.ExpandVariables:          ftpSite.Messages.ExpandVariables,
	}
	if err := d.Set(messageKeys.Key, []interface{}{messages}); err != nil {
		return err
	}

	fileHandlingKeys := ftpSiteSchema.FileHandlingSchema
	fileHandling := map[string]interface{}{
		fileHandlingKeys.KeepPartialUploads:         ftpSite.FileHandling.KeepPartialUploads,
		fileHandlingKeys.AllowReplaceOnRename:       ftpSite.FileHandling.AllowReplaceOnRename,
		fileHandlingKeys.AllowReadUploadsInProgress: ftpSite.FileHandling.AllowReadUploadsInProgress,
	}
	if err := d.Set(fileHandlingKeys.Key, []interface{}{fileHandling}); err != nil {
		return err
	}

	firewallKeys := ftpSiteSchema.FirewallSupportSchema
	firewall := map[string]interface{}{firewallKeys.ExternalIp4Address: ftpSite.FirewallSupport.ExternalIp4Address}
	return d.Set(firewallKeys.Key, []interface{}{firewall})
}

func mapToFtpSite(d *schema.ResourceData) agent.FtpSite {
	bindings := []agent.FtpBinding{}
	for _, entry := range d.Get(ftpSiteSchema.BindingSchema.Key).(*schema.Set).List() {
		block := entry.(map[string]interface{})
		bindings = append(bindings, agent.FtpBinding{
			Ip:         block[ftpSiteSchema.BindingSchema.Ip].(string),
			Port:       block[ftpSiteSchema.BindingSchema.Port].(int),
			HostHeader: block[ftpSiteSchema.BindingSchema.HostHeader].(string),
		})
	}
	if len(bindings) == 0 {
		bindings = append(bindings, agent.FtpBinding{
			Ip:         ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.Ip].Default.(string),
			Port:       ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.Port].Default.(int),
			HostHeader: ftpBindingBlockSchema[ftpSiteSchema.BindingSchema.HostHeader].Default.(string),
		})
	}

	return agent.FtpSite{
		Name:            d.Get(ftpSiteSchema.Name).(string),
		PhysicalPath:    d.Get(ftpSiteSchema.PhysicalPath).(string),
		Username:        d.Get(ftpSiteSchema.Username).(string),
		Password:        d.Get(ftpSiteSchema.Password).(string),
		ServerAutoStart: d.Get(ftpSiteSchema.ServerAutoStart).(bool),
		AllowUtf8:       d.Get(ftpSiteSchema.AllowUtf8).(bool),
		Bindings:        bindings,
		Ssl:             mapToFtpSsl(d),
		Authentication:  mapToFtpAuthentication(d),
		UserIsolation:   mapToFtpUserIsolation(d),
		Connections:     mapToFtpConnections(d),
		Messages:        mapToFtpMessages(d),
		FileHandling:    mapToFtpFileHandling(d),
		FirewallSupport: mapToFtpFirewallSupport(d),
	}
}

func mapToFtpSsl(d *schema.ResourceData) agent.FtpSsl {
	keys := ftpSiteSchema.SslSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpSsl{
		ControlChannelPolicy:  blockString(block, ftpSslBlockSchema, keys.ControlChannelPolicy),
		DataChannelPolicy:     blockString(block, ftpSslBlockSchema, keys.DataChannelPolicy),
		CertificateThumbprint: blockString(block, ftpSslBlockSchema, keys.CertificateThumbprint),
		CertificateStoreName:  blockString(block, ftpSslBlockSchema, keys.CertificateStoreName),
		RequireSsl128:         blockBool(block, ftpSslBlockSchema, keys.RequireSsl128),
	}
}

func mapToFtpAuthentication(d *schema.ResourceData) agent.FtpAuthentication {
	keys := ftpSiteSchema.AuthenticationSchema
	block := firstBlock(d.Get(keys.Key))

	anonymousSchema := ftpAuthenticationBlockSchema[keys.AnonymousKey].Elem.(*schema.Resource).Schema
	anonymous := firstBlock(block[keys.AnonymousKey])
	basicSchema := ftpAuthenticationBlockSchema[keys.BasicKey].Elem.(*schema.Resource).Schema
	basic := firstBlock(block[keys.BasicKey])
	clientCertificateSchema := ftpAuthenticationBlockSchema[keys.ClientCertificateKey].Elem.(*schema.Resource).Schema
	clientCertificate := firstBlock(block[keys.ClientCertificateKey])

	return agent.FtpAuthentication{
		Anonymous: agent.FtpAnonymousAuthentication{
			Enabled:            blockBool(anonymous, anonymousSchema, keys.Anonymous.Enabled),
			Username:           blockString(anonymous, anonymousSchema, keys.Anonymous.Username),
			Password:           blockString(anonymous, anonymousSchema, keys.Anonymous.Password),
			DefaultLogonDomain: blockString(anonymous, anonymousSchema, keys.Anonymous.DefaultLogonDomain),
			LogonMethod:        blockString(anonymous, anonymousSchema, keys.Anonymous.LogonMethod),
		},
		Basic: agent.FtpBasicAuthentication{
			Enabled:            blockBool(basic, basicSchema, keys.Basic.Enabled),
			DefaultLogonDomain: blockString(basic, basicSchema, keys.Basic.DefaultLogonDomain),
			LogonMethod:        blockString(basic, basicSchema, keys.Basic.LogonMethod),
		},
		ClientCertificate: agent.FtpClientCertificateAuthentication{
			Enabled: blockBool(clientCertificate, clientCertificateSchema, keys.ClientCertificate.Enabled),
		},
	}
}

func mapToFtpUserIsolation(d *schema.ResourceData) agent.FtpUserIsolation {
	keys := ftpSiteSchema.UserIsolationSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpUserIsolation{
		Mode: blockString(block, ftpUserIsolationBlockSchema, keys.Mode),
	}
}

func mapToFtpConnections(d *schema.ResourceData) agent.FtpConnections {
	keys := ftpSiteSchema.ConnectionsSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpConnections{
		MaxConnections:         blockInt(block, ftpConnectionsBlockSchema, keys.MaxConnections),
		ControlChannelTimeout:  blockInt(block, ftpConnectionsBlockSchema, keys.ControlChannelTimeout),
		DataChannelTimeout:     blockInt(block, ftpConnectionsBlockSchema, keys.DataChannelTimeout),
		UnauthenticatedTimeout: blockInt(block, ftpConnectionsBlockSchema, keys.UnauthenticatedTimeout),
		MinBytesPerSecond:      blockInt(block, ftpConnectionsBlockSchema, keys.MinBytesPerSecond),
		MaxBandwidth:           blockInt(block, ftpConnectionsBlockSchema, keys.MaxBandwidth),
		ResetOnMaxConnections:  blockBool(block, ftpConnectionsBlockSchema, keys.ResetOnMaxConnections),
		ServerListenBacklog:    blockInt(block, ftpConnectionsBlockSchema, keys.ServerListenBacklog),
	}
}

func mapToFtpMessages(d *schema.ResourceData) agent.FtpMessages {
	keys := ftpSiteSchema.MessagesSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpMessages{
		Banner:                   blockString(block, ftpMessagesBlockSchema, keys.Banner),
		Greeting:                 blockString(block, ftpMessagesBlockSchema, keys.Greeting),
		Exit:                     blockString(block, ftpMessagesBlockSchema, keys.Exit),
		MaxClients:               blockString(block, ftpMessagesBlockSchema, keys.MaxClients),
		SuppressDefaultBanner:    blockBool(block, ftpMessagesBlockSchema, keys.SuppressDefaultBanner),
		AllowLocalDetailedErrors: blockBool(block, ftpMessagesBlockSchema, keys.AllowLocalDetailedErrors),
		ExpandVariables:          blockBool(block, ftpMessagesBlockSchema, keys.ExpandVariables),
	}
}

func mapToFtpFileHandling(d *schema.ResourceData) agent.FtpFileHandling {
	keys := ftpSiteSchema.FileHandlingSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpFileHandling{
		KeepPartialUploads:         blockBool(block, ftpFileHandlingBlockSchema, keys.KeepPartialUploads),
		AllowReplaceOnRename:       blockBool(block, ftpFileHandlingBlockSchema, keys.AllowReplaceOnRename),
		AllowReadUploadsInProgress: blockBool(block, ftpFileHandlingBlockSchema, keys.AllowReadUploadsInProgress),
	}
}

func mapToFtpFirewallSupport(d *schema.ResourceData) agent.FtpFirewallSupport {
	keys := ftpSiteSchema.FirewallSupportSchema
	block := firstBlock(d.Get(keys.Key))

	return agent.FtpFirewallSupport{
		ExternalIp4Address: blockString(block, ftpFirewallSupportBlockSchema, keys.ExternalIp4Address),
	}
}
