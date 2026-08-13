package agent

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// IIS keeps FTP sites in the very same IIS:\Sites collection as web sites, and
// tells the two apart by the protocol of their bindings: a site bound over
// "ftp" is an FTP site. Everything an FTP site configures beyond that lives in
// its <ftpServer> element, which the WebAdministration provider exposes as
// dotted property names below the site - "ftpServer.security.ssl.ssl128" and
// the like - so the reads and writes here address the site exactly the way
// web_site.go does.
//
// The one exception is the authorization rules, which are a configuration
// collection rather than site attributes and are handled at the bottom of this
// file.

type FtpSite struct {
	Id              string
	Name            string
	State           string
	PhysicalPath    string
	Username        string
	Password        string
	ServerAutoStart bool
	AllowUtf8       bool
	Bindings        []FtpBinding
	Ssl             FtpSsl
	Authentication  FtpAuthentication
	UserIsolation   FtpUserIsolation
	Connections     FtpConnections
	Messages        FtpMessages
	FileHandling    FtpFileHandling
	FirewallSupport FtpFirewallSupport
}

// FtpBinding is an FTP site's binding. Unlike an HTTP binding it carries no
// certificate of its own: FTP over SSL is configured once for the whole site,
// through FtpSsl.
type FtpBinding struct {
	Ip         string
	Port       int
	HostHeader string
}

type FtpSsl struct {
	ControlChannelPolicy  string
	DataChannelPolicy     string
	CertificateThumbprint string
	CertificateStoreName  string
	RequireSsl128         bool
}

type FtpAuthentication struct {
	Anonymous         FtpAnonymousAuthentication
	Basic             FtpBasicAuthentication
	ClientCertificate FtpClientCertificateAuthentication
}

type FtpAnonymousAuthentication struct {
	Enabled            bool
	Username           string
	Password           string
	DefaultLogonDomain string
	LogonMethod        string
}

type FtpBasicAuthentication struct {
	Enabled            bool
	DefaultLogonDomain string
	LogonMethod        string
}

type FtpClientCertificateAuthentication struct {
	Enabled bool
}

type FtpUserIsolation struct {
	Mode string
}

type FtpConnections struct {
	MaxConnections         int
	ControlChannelTimeout  int
	DataChannelTimeout     int
	UnauthenticatedTimeout int
	MinBytesPerSecond      int
	MaxBandwidth           int
	ResetOnMaxConnections  bool
	ServerListenBacklog    int
}

type FtpMessages struct {
	Banner                   string
	Greeting                 string
	Exit                     string
	MaxClients               string
	SuppressDefaultBanner    bool
	AllowLocalDetailedErrors bool
	ExpandVariables          bool
}

type FtpFileHandling struct {
	KeepPartialUploads         bool
	AllowReplaceOnRename       bool
	AllowReadUploadsInProgress bool
}

type FtpFirewallSupport struct {
	ExternalIp4Address string
}

// FtpProtocol is the binding protocol that marks a site as an FTP site.
const FtpProtocol = "ftp"

type ftpSiteResponse struct {
	Id              int                      `json:"id"`
	Name            string                   `json:"name"`
	State           string                   `json:"state"`
	PhysicalPath    string                   `json:"physicalPath"`
	Username        string                   `json:"userName"`
	Password        string                   `json:"password"`
	ServerAutoStart bool                     `json:"serverAutoStart"`
	AllowUtf8       bool                     `json:"allowUtf8"`
	Bindings        []ftpBindingResponse     `json:"bindings"`
	Ssl             ftpSslResponse           `json:"ssl"`
	Authentication  ftpAuthenticationResonse `json:"authentication"`
	UserIsolation   FtpUserIsolation         `json:"userIsolation"`
	Connections     FtpConnections           `json:"connections"`
	Messages        FtpMessages              `json:"messages"`
	FileHandling    FtpFileHandling          `json:"fileHandling"`
	FirewallSupport FtpFirewallSupport       `json:"firewallSupport"`
}

type ftpBindingResponse struct {
	Protocol           string                     `json:"protocol"`
	BindingInformation bindingInformationResponse `json:"bindingInformation"`
}

type ftpSslResponse struct {
	ControlChannelPolicy  string `json:"controlChannelPolicy"`
	DataChannelPolicy     string `json:"dataChannelPolicy"`
	CertificateThumbprint string `json:"serverCertHash"`
	CertificateStoreName  string `json:"serverCertStoreName"`
	RequireSsl128         bool   `json:"ssl128"`
}

type ftpAuthenticationResonse struct {
	Anonymous         FtpAnonymousAuthentication         `json:"anonymous"`
	Basic             FtpBasicAuthentication             `json:"basic"`
	ClientCertificate FtpClientCertificateAuthentication `json:"clientCertificate"`
}

// ftpSiteQuery projects the site into exactly the fields this provider manages.
//
// Piping the site straight into ConvertTo-Json the way GetWebSite does is not
// an option here: an FTP site's <ftpServer> element carries the whole
// configuration schema behind it, and serializing it deep enough to reach the
// settings below produces megabytes of reflected type metadata. Naming the
// fields also pins down how the enum-valued ones are rendered - cast to string
// they come back as the names IIS documents ("SslRequire", "ClearText") rather
// than as the numbers behind them.
func ftpSiteQuery(name string) string {
	return fmt.Sprintf(`Import-Module WebAdministration;
		$site = Get-Item %s -ErrorAction SilentlyContinue;
		if ($null -ne $site) {
			$ftp = $site.ftpServer;
			$result = [ordered]@{
				id = [int]$site.id;
				name = [string]$site.name;
				state = [string]$site.state;
				physicalPath = [string]$site.physicalPath;
				userName = [string]$site.userName;
				password = [string]$site.password;
				serverAutoStart = [bool]$site.serverAutoStart;
				allowUtf8 = [bool]$ftp.allowUTF8;
				bindings = @($site.bindings.Collection | ForEach-Object { [ordered]@{
					protocol = [string]$_.protocol;
					bindingInformation = [string]$_.bindingInformation;
				} });
				ssl = [ordered]@{
					controlChannelPolicy = [string]$ftp.security.ssl.controlChannelPolicy;
					dataChannelPolicy = [string]$ftp.security.ssl.dataChannelPolicy;
					serverCertHash = [string]$ftp.security.ssl.serverCertHash;
					serverCertStoreName = [string]$ftp.security.ssl.serverCertStoreName;
					ssl128 = [bool]$ftp.security.ssl.ssl128;
				};
				authentication = [ordered]@{
					anonymous = [ordered]@{
						Enabled = [bool]$ftp.security.authentication.anonymousAuthentication.enabled;
						Username = [string]$ftp.security.authentication.anonymousAuthentication.userName;
						Password = [string]$ftp.security.authentication.anonymousAuthentication.password;
						DefaultLogonDomain = [string]$ftp.security.authentication.anonymousAuthentication.defaultLogonDomain;
						LogonMethod = [string]$ftp.security.authentication.anonymousAuthentication.logonMethod;
					};
					basic = [ordered]@{
						Enabled = [bool]$ftp.security.authentication.basicAuthentication.enabled;
						DefaultLogonDomain = [string]$ftp.security.authentication.basicAuthentication.defaultLogonDomain;
						LogonMethod = [string]$ftp.security.authentication.basicAuthentication.logonMethod;
					};
					clientCertificate = [ordered]@{
						Enabled = [bool]$ftp.security.authentication.clientCertAuthentication.enabled;
					};
				};
				userIsolation = [ordered]@{ Mode = [string]$ftp.userIsolation.mode };
				connections = [ordered]@{
					MaxConnections = [long]$ftp.connections.maxConnections;
					ControlChannelTimeout = [long]$ftp.connections.controlChannelTimeout;
					DataChannelTimeout = [long]$ftp.connections.dataChannelTimeout;
					UnauthenticatedTimeout = [long]$ftp.connections.unauthenticatedTimeout;
					MinBytesPerSecond = [long]$ftp.connections.minBytesPerSecond;
					MaxBandwidth = [long]$ftp.connections.maxBandwidth;
					ResetOnMaxConnections = [bool]$ftp.connections.resetOnMaxConnections;
					ServerListenBacklog = [long]$ftp.connections.serverListenBacklog;
				};
				messages = [ordered]@{
					Banner = [string]$ftp.messages.bannerMessage;
					Greeting = [string]$ftp.messages.greetingMessage;
					Exit = [string]$ftp.messages.exitMessage;
					MaxClients = [string]$ftp.messages.maxClientsMessage;
					SuppressDefaultBanner = [bool]$ftp.messages.suppressDefaultBanner;
					AllowLocalDetailedErrors = [bool]$ftp.messages.allowLocalDetailedErrors;
					ExpandVariables = [bool]$ftp.messages.expandVariables;
				};
				fileHandling = [ordered]@{
					KeepPartialUploads = [bool]$ftp.fileHandling.keepPartialUploads;
					AllowReplaceOnRename = [bool]$ftp.fileHandling.allowReplaceOnRename;
					AllowReadUploadsInProgress = [bool]$ftp.fileHandling.allowReadUploadsInProgress;
				};
				firewallSupport = [ordered]@{ ExternalIp4Address = [string]$ftp.firewallSupport.externalIp4Address };
			};
			ConvertTo-Json -InputObject $result -Compress -Depth 5;
		}
	`, psQuote(ftpSitePSPath(name)))
}

func ftpSitePSPath(name string) string {
	return fmt.Sprintf(`IIS:\Sites\%s`, name)
}

func (client Client) GetFtpSite(name string) (*FtpSite, error) {
	bytes, err := client.ExecuteQuery(ftpSiteQuery(name))
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("FTP site '%s' could not be found at the host", name)
	}

	var response ftpSiteResponse
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, fmt.Errorf("could not read the FTP site '%s': %w", name, err)
	}

	ftpSite := mapFtpSite(&response)

	// Web sites and FTP sites share IIS:\Sites, so a name that resolves to a
	// site is not yet proof that it is the kind of site being asked about.
	// Refusing here keeps an iis_ftp_site from silently adopting - and then
	// rewriting the bindings of - a web site that happens to share its name.
	if len(ftpSite.Bindings) == 0 {
		return nil, fmt.Errorf("site '%s' exists at the host but has no FTP binding, so it is not an FTP site", name)
	}

	return ftpSite, nil
}

func (client Client) CreateFtpSite(ftpSite FtpSite) (*FtpSite, error) {
	physicalPath := strings.ReplaceAll(ftpSite.PhysicalPath, "/", `\`)

	// New-WebFtpSite always creates the site on a binding, defaulting to *:21:
	// when none is given. Creating it straight on its first configured binding
	// avoids having to replace that default right afterwards; the rest of the
	// bindings are applied by the update that follows.
	command := fmt.Sprintf(`%s
		New-WebFtpSite -Name %s -PhysicalPath $path%s -Force;
	`, ensurePhysicalPathScript(physicalPath), psQuote(ftpSite.Name), newFtpSiteBindingArgs(ftpSite.Bindings))
	if _, err := client.Execute(command); err != nil {
		return nil, err
	}

	if err := client.updateFtpSite(ftpSite); err != nil {
		if deleteErr := client.DeleteFtpSite(ftpSite.Name); deleteErr != nil {
			return nil, fmt.Errorf("%w (rolling back FTP site '%s' also failed: %v)", err, ftpSite.Name, deleteErr)
		}
		return nil, err
	}

	return client.GetFtpSite(ftpSite.Name)
}

func (client Client) UpdateFtpSite(ftpSite FtpSite) error {
	existing, err := client.GetFtpSite(ftpSite.Name)
	if err != nil {
		return err
	}

	if err := client.updateFtpSite(ftpSite); err != nil {
		client.updateFtpSite(*existing)
		return err
	}

	return nil
}

func (client Client) updateFtpSite(ftpSite FtpSite) error {
	physicalPath := strings.ReplaceAll(ftpSite.PhysicalPath, "/", `\`)

	var sb strings.Builder
	sb.WriteString(`Import-Module WebAdministration;`)
	sb.WriteString(ensurePhysicalPathScript(physicalPath))

	setProp := fmt.Sprintf(`Set-ItemProperty -Path %s`, psQuote(ftpSitePSPath(ftpSite.Name)))
	set := func(name string, value string) {
		sb.WriteString(fmt.Sprintf(`%s -Name %s -Value %s;`, setProp, name, value))
	}
	setString := func(name string, value string) { set(name, psQuote(value)) }
	setBool := func(name string, value bool) { set(name, psQuote(toPascalCase(value))) }
	setInt := func(name string, value int) { set(name, strconv.Itoa(value)) }

	sb.WriteString(fmt.Sprintf(`%s -Name physicalPath -Value $path;`, setProp))
	setBool("serverAutoStart", ftpSite.ServerAutoStart)
	setString("userName", ftpSite.Username)
	setString("password", ftpSite.Password)
	setBool("ftpServer.allowUTF8", ftpSite.AllowUtf8)

	setString("ftpServer.security.ssl.controlChannelPolicy", ftpSite.Ssl.ControlChannelPolicy)
	setString("ftpServer.security.ssl.dataChannelPolicy", ftpSite.Ssl.DataChannelPolicy)
	setString("ftpServer.security.ssl.serverCertHash", ftpSite.Ssl.CertificateThumbprint)
	setString("ftpServer.security.ssl.serverCertStoreName", certificateStoreName(ftpSite.Ssl.CertificateStoreName))
	setBool("ftpServer.security.ssl.ssl128", ftpSite.Ssl.RequireSsl128)

	anonymous := ftpSite.Authentication.Anonymous
	setBool("ftpServer.security.authentication.anonymousAuthentication.enabled", anonymous.Enabled)
	setString("ftpServer.security.authentication.anonymousAuthentication.userName", anonymous.Username)
	setString("ftpServer.security.authentication.anonymousAuthentication.password", anonymous.Password)
	setString("ftpServer.security.authentication.anonymousAuthentication.defaultLogonDomain", anonymous.DefaultLogonDomain)
	setString("ftpServer.security.authentication.anonymousAuthentication.logonMethod", anonymous.LogonMethod)

	basic := ftpSite.Authentication.Basic
	setBool("ftpServer.security.authentication.basicAuthentication.enabled", basic.Enabled)
	setString("ftpServer.security.authentication.basicAuthentication.defaultLogonDomain", basic.DefaultLogonDomain)
	setString("ftpServer.security.authentication.basicAuthentication.logonMethod", basic.LogonMethod)

	setBool("ftpServer.security.authentication.clientCertAuthentication.enabled", ftpSite.Authentication.ClientCertificate.Enabled)

	setString("ftpServer.userIsolation.mode", ftpSite.UserIsolation.Mode)

	connections := ftpSite.Connections
	setInt("ftpServer.connections.maxConnections", connections.MaxConnections)
	setInt("ftpServer.connections.controlChannelTimeout", connections.ControlChannelTimeout)
	setInt("ftpServer.connections.dataChannelTimeout", connections.DataChannelTimeout)
	setInt("ftpServer.connections.unauthenticatedTimeout", connections.UnauthenticatedTimeout)
	setInt("ftpServer.connections.minBytesPerSecond", connections.MinBytesPerSecond)
	setInt("ftpServer.connections.maxBandwidth", connections.MaxBandwidth)
	setBool("ftpServer.connections.resetOnMaxConnections", connections.ResetOnMaxConnections)
	setInt("ftpServer.connections.serverListenBacklog", connections.ServerListenBacklog)

	messages := ftpSite.Messages
	setString("ftpServer.messages.bannerMessage", messages.Banner)
	setString("ftpServer.messages.greetingMessage", messages.Greeting)
	setString("ftpServer.messages.exitMessage", messages.Exit)
	setString("ftpServer.messages.maxClientsMessage", messages.MaxClients)
	setBool("ftpServer.messages.suppressDefaultBanner", messages.SuppressDefaultBanner)
	setBool("ftpServer.messages.allowLocalDetailedErrors", messages.AllowLocalDetailedErrors)
	setBool("ftpServer.messages.expandVariables", messages.ExpandVariables)

	fileHandling := ftpSite.FileHandling
	setBool("ftpServer.fileHandling.keepPartialUploads", fileHandling.KeepPartialUploads)
	setBool("ftpServer.fileHandling.allowReplaceOnRename", fileHandling.AllowReplaceOnRename)
	setBool("ftpServer.fileHandling.allowReadUploadsInProgress", fileHandling.AllowReadUploadsInProgress)

	setString("ftpServer.firewallSupport.externalIp4Address", ftpSite.FirewallSupport.ExternalIp4Address)

	if len(ftpSite.Bindings) > 0 {
		bindings, err := psBindingCollection(asBindings(ftpSite.Bindings))
		if err != nil {
			return err
		}
		set("bindings", bindings)
	}

	_, err := client.Execute(sb.String())
	return err
}

func (client Client) DeleteFtpSite(name string) error {
	// The authorization rules live in a <location> tag of their own in
	// applicationHost.config, which removing the site does not take with it.
	// Clearing them first keeps a site of the same name from being created
	// later on top of whatever the previous one authorized.
	command := fmt.Sprintf(`%s
		Remove-Website -Name %s;
	`, clearFtpAuthorizationScript(name), psQuote(name))
	_, err := client.Execute(command)
	return err
}

// newFtpSiteBindingArgs renders the New-WebFtpSite arguments describing the
// site's first binding, for the same reason newWebSiteBindingArgs does: a site
// cannot exist without one, and left to itself the cmdlet picks *:21:.
func newFtpSiteBindingArgs(bindings []FtpBinding) string {
	if len(bindings) == 0 {
		return ""
	}

	binding := bindings[0]
	var sb strings.Builder
	if binding.Port > 0 {
		sb.WriteString(fmt.Sprintf(" -Port %d", binding.Port))
	}
	// The cmdlet already binds every unassigned address by default, and not
	// every version of it accepts "*" spelled out.
	if binding.Ip != "" && binding.Ip != "*" {
		sb.WriteString(fmt.Sprintf(" -IPAddress %s", psQuote(binding.Ip)))
	}
	if binding.HostHeader != "" {
		sb.WriteString(fmt.Sprintf(" -HostHeader %s", psQuote(binding.HostHeader)))
	}

	return sb.String()
}

// asBindings widens FTP bindings into the type the shared binding rendering
// works on, so that the collection is written - and its duplicates rejected -
// exactly the way a web site's is.
func asBindings(bindings []FtpBinding) []Binding {
	widened := make([]Binding, 0, len(bindings))
	for _, binding := range bindings {
		widened = append(widened, Binding{
			Protocol:   FtpProtocol,
			Ip:         binding.Ip,
			Port:       binding.Port,
			HostHeader: binding.HostHeader,
		})
	}

	return widened
}

func mapFtpSite(response *ftpSiteResponse) *FtpSite {
	bindings := []FtpBinding{}
	for _, binding := range response.Bindings {
		// A site can carry both FTP and HTTP bindings; only the FTP ones
		// belong to this resource.
		if !strings.EqualFold(binding.Protocol, FtpProtocol) {
			continue
		}

		bindings = append(bindings, FtpBinding{
			Ip:         binding.BindingInformation.Ip,
			Port:       binding.BindingInformation.Port,
			HostHeader: binding.BindingInformation.HostHeader,
		})
	}

	return &FtpSite{
		Id:              strconv.Itoa(response.Id),
		Name:            response.Name,
		State:           response.State,
		PhysicalPath:    response.PhysicalPath,
		Username:        response.Username,
		Password:        response.Password,
		ServerAutoStart: response.ServerAutoStart,
		AllowUtf8:       response.AllowUtf8,
		Bindings:        bindings,
		Ssl: FtpSsl{
			ControlChannelPolicy:  response.Ssl.ControlChannelPolicy,
			DataChannelPolicy:     response.Ssl.DataChannelPolicy,
			CertificateThumbprint: response.Ssl.CertificateThumbprint,
			CertificateStoreName:  certificateStoreName(response.Ssl.CertificateStoreName),
			RequireSsl128:         response.Ssl.RequireSsl128,
		},
		Authentication: FtpAuthentication{
			Anonymous:         response.Authentication.Anonymous,
			Basic:             response.Authentication.Basic,
			ClientCertificate: response.Authentication.ClientCertificate,
		},
		UserIsolation:   response.UserIsolation,
		Connections:     response.Connections,
		Messages:        response.Messages,
		FileHandling:    response.FileHandling,
		FirewallSupport: response.FirewallSupport,
	}
}

// FtpAuthorizationRule is one entry of a site's FTP authorization collection:
// who may reach the site's content, and what they may do with it.
type FtpAuthorizationRule struct {
	AccessType  string
	Users       []string
	Roles       []string
	Permissions []string
}

// Access types and permissions as IIS names them. The configuration stores
// both as numbers - the permissions as a bit field - which is what MWA reads
// back, so the two are mapped here rather than exposed as numbers.
const (
	FtpAccessAllow = "Allow"
	FtpAccessDeny  = "Deny"

	FtpPermissionRead  = "Read"
	FtpPermissionWrite = "Write"

	ftpAccessTypeAllow    = 0
	ftpAccessTypeDeny     = 1
	ftpPermissionReadBit  = 1
	ftpPermissionWriteBit = 2
)

// ftpAuthorizationFilter is the configuration section holding the rules.
const ftpAuthorizationFilter = "/system.ftpServer/security/authorization"

// The section is locked at the server level by default, so it cannot be
// written through the site's own PSPath the way a web.config section is.
// Addressing applicationHost.config with a -Location of the site name writes
// the same <location> tag IIS Manager does, and is allowed.
func ftpAuthorizationLocationArgs(site string) string {
	return fmt.Sprintf(`-Filter "%s" -PSPath 'IIS:\' -Location %s`, ftpAuthorizationFilter, psQuote(site))
}

// ListFtpAuthorizationRules returns the authorization rules the site declares
// itself, leaving out any it inherits from the server.
//
// This goes through Microsoft.Web.Administration for the same reason the
// collection reads in web_site.go do: the cmdlets only report the effective
// collection, so a site that declares nothing would still read back whatever
// the server declares and then offer to delete it on the next plan.
func (client Client) ListFtpAuthorizationRules(site string) ([]FtpAuthorizationRule, error) {
	command := fmt.Sprintf(`%[1]s
		$collection = $serverManager.GetApplicationHostConfiguration().GetSection('system.ftpServer/security/authorization', %[2]s).GetCollection();
		$local = @($collection | Where-Object { $_.IsLocallyStored } | ForEach-Object { [PSCustomObject]@{
			accessType = [int]$_['accessType'];
			users = [string]$_['users'];
			roles = [string]$_['roles'];
			permissions = [int]$_['permissions'];
		} });
		ConvertTo-Json -InputObject $local -Compress;
	`, mwaPreamble, psQuote(site))

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	var entries []struct {
		AccessType  int    `json:"accessType"`
		Users       string `json:"users"`
		Roles       string `json:"roles"`
		Permissions int    `json:"permissions"`
	}
	if err := json.Unmarshal(*bytes, &entries); err != nil {
		return nil, fmt.Errorf("could not read the FTP authorization rules of '%s': %w", site, err)
	}

	rules := make([]FtpAuthorizationRule, 0, len(entries))
	for _, entry := range entries {
		rules = append(rules, FtpAuthorizationRule{
			AccessType:  ftpAccessTypeName(entry.AccessType),
			Users:       splitFtpList(entry.Users),
			Roles:       splitFtpList(entry.Roles),
			Permissions: ftpPermissionNames(entry.Permissions),
		})
	}

	return rules, nil
}

// SetFtpAuthorizationRules makes the site's own authorization rules exactly the
// given list.
//
// The collection is cleared and rewritten rather than diffed: a rule is
// identified by the whole of its contents, so there is nothing to address an
// existing one by, and the order decides which rule IIS applies first.
func (client Client) SetFtpAuthorizationRules(site string, rules []FtpAuthorizationRule) error {
	var script strings.Builder
	script.WriteString(`Import-Module WebAdministration;`)
	script.WriteString(clearFtpAuthorizationScript(site))
	for _, rule := range rules {
		script.WriteString(fmt.Sprintf(
			"Add-WebConfiguration %s -Value @{accessType=%d;users=%s;roles=%s;permissions=%d};\n",
			ftpAuthorizationLocationArgs(site), ftpAccessTypeValue(rule.AccessType),
			psQuote(strings.Join(rule.Users, ",")), psQuote(strings.Join(rule.Roles, ",")),
			ftpPermissionsValue(rule.Permissions)))
	}

	_, err := client.Execute(script.String())
	return err
}

// clearFtpAuthorizationScript removes the site's own authorization rules. It is
// safe to run against a site that declares none - clearing a location that was
// never written is not an error.
func clearFtpAuthorizationScript(site string) string {
	return fmt.Sprintf("Clear-WebConfiguration %s;\n", ftpAuthorizationLocationArgs(site))
}

func ftpAccessTypeName(value int) string {
	if value == ftpAccessTypeDeny {
		return FtpAccessDeny
	}

	return FtpAccessAllow
}

func ftpAccessTypeValue(name string) int {
	if strings.EqualFold(name, FtpAccessDeny) {
		return ftpAccessTypeDeny
	}

	return ftpAccessTypeAllow
}

func ftpPermissionNames(value int) []string {
	permissions := []string{}
	if value&ftpPermissionReadBit != 0 {
		permissions = append(permissions, FtpPermissionRead)
	}
	if value&ftpPermissionWriteBit != 0 {
		permissions = append(permissions, FtpPermissionWrite)
	}

	return permissions
}

func ftpPermissionsValue(names []string) int {
	value := 0
	for _, name := range names {
		switch {
		case strings.EqualFold(name, FtpPermissionRead):
			value |= ftpPermissionReadBit
		case strings.EqualFold(name, FtpPermissionWrite):
			value |= ftpPermissionWriteBit
		}
	}

	return value
}

// splitFtpList reads the comma-separated user and role lists IIS stores as a
// single attribute. An empty attribute is no entries rather than one empty one.
func splitFtpList(value string) []string {
	entries := []string{}
	for _, entry := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(entry); trimmed != "" {
			entries = append(entries, trimmed)
		}
	}

	return entries
}
