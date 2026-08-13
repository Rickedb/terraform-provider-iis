package iis

type applicationPoolSchemaKeys struct {
	Id                 string
	Name               string
	State              string
	AutoStart          string
	StartMode          string
	PipelineMode       string
	RuntimeVersion     string
	Enable32Bit        string
	QueueLength        string
	ProcessModelSchema applicationPoolProcessModelSchemaKeys
	RecyclingSchema    applicationPoolRecyclingSchemaKeys
	CPUSchema          applicationPoolCPUSchemaKeys
	FailureSchema      applicationPoolFailureSchemaKeys
}

type applicationPoolProcessModelSchemaKeys struct {
	Key                 string
	IdentityType        string
	Username            string
	Password            string
	LoadUserProfile     string
	IdleTimeout         string
	IdleTimeoutAction   string
	MaxProcesses        string
	PingingEnabled      string
	PingingInterval     string
	PingingResponseTime string
	StartupTimeLimit    string
	ShutdownTimeLimit   string
}

type applicationPoolRecyclingSchemaKeys struct {
	Key                          string
	DisableOverlappedRecycle     string
	DisableRecycleOnConfigChange string
	PeriodicRestartSchema        periodicRestartSchemaKeys
}

type periodicRestartSchemaKeys struct {
	Key           string
	PrivateMemory string
	RequestLimit  string
	VirtualMemory string
}

type applicationPoolCPUSchemaKeys struct {
	Key                      string
	Limit                    string
	Action                   string
	ProcessorAffinityEnabled string
	ProcessorAffinityMask32  string
	ProcessorAffinityMask64  string
}

type applicationPoolFailureSchemaKeys struct {
	Key                           string
	RapidFailProtectionEnabled    string
	RapidFailProtectionMaxCrashes string
	OrphanWorkerProcessEnabled    string
	OrphanActionExe               string
	OrphanActionParams            string
	AutoShutdownExe               string
	AutoShutdownParams            string
	LoadBalancerCapabilities      string
}

var applicationPoolSchema = applicationPoolSchemaKeys{
	Id:             "id",
	Name:           "name",
	State:          "state",
	AutoStart:      "auto_start",
	StartMode:      "start_mode",
	PipelineMode:   "pipeline_mode",
	RuntimeVersion: "runtime_version",
	Enable32Bit:    "enable_32bit",
	QueueLength:    "queue_length",
	ProcessModelSchema: applicationPoolProcessModelSchemaKeys{
		Key:                 "process_model",
		IdentityType:        "identity_type",
		Username:            "username",
		Password:            "password",
		LoadUserProfile:     "load_user_profile",
		IdleTimeout:         "idle_timeout",
		IdleTimeoutAction:   "idle_timeout_action",
		MaxProcesses:        "max_processes",
		PingingEnabled:      "pinging_enabled",
		PingingInterval:     "pinging_interval",
		PingingResponseTime: "pinging_response_time",
		StartupTimeLimit:    "startup_time_limit",
		ShutdownTimeLimit:   "shutdown_time_limit",
	},
	RecyclingSchema: applicationPoolRecyclingSchemaKeys{
		Key:                          "recycling",
		DisableOverlappedRecycle:     "disable_overlapped_recycle",
		DisableRecycleOnConfigChange: "disable_recycle_on_config_change",
		PeriodicRestartSchema: periodicRestartSchemaKeys{
			Key:           "periodic_restart",
			PrivateMemory: "private_memory",
			RequestLimit:  "request_limit",
			VirtualMemory: "virtual_memory",
		},
	},
	CPUSchema: applicationPoolCPUSchemaKeys{
		Key:                      "cpu",
		Limit:                    "limit",
		Action:                   "action",
		ProcessorAffinityEnabled: "processor_affinity_enabled",
		ProcessorAffinityMask32:  "processor_affinity_mask32",
		ProcessorAffinityMask64:  "processor_affinity_mask64",
	},
	FailureSchema: applicationPoolFailureSchemaKeys{
		Key:                           "rapid_fail_protection",
		RapidFailProtectionEnabled:    "enabled",
		RapidFailProtectionMaxCrashes: "max_crashes",
		OrphanWorkerProcessEnabled:    "orphan_worker_process_enabled",
		OrphanActionExe:               "orphan_action_exe",
		OrphanActionParams:            "orphan_action_params",
		AutoShutdownExe:               "auto_shutdown_exe",
		AutoShutdownParams:            "auto_shutdown_params",
		LoadBalancerCapabilities:      "load_balancer_capabilities",
	},
}

type webSiteSchemaKeys struct {
	Id                               string
	Name                             string
	ApplicationPoolName              string
	State                            string
	PhysicalPath                     string
	Username                         string
	Password                         string
	BindingSchema                    webSiteBindingSchemaKeys
	TraceFailedRequestsLoggingSchema traceFailedRequestsLoggingSchemaKeys
	HstsSchema                       hstsSchemaKeys
	DirectoryBrowsingSchema          webSiteDirectoryBrowsingSchemaKeys
	HttpRedirectSchema               webSiteHttpRedirectSchemaKeys
	AuthenticationSchema             webSiteAuthenticationSchemaKeys
	DefaultDocumentSchema            defaultDocumentSchemaKeys
	CustomHeaderSchema               webSiteCustomHeaderSchemaKeys
}

// The blocks below configure, at the site root, the same IIS sections the
// standalone iis_* resources configure at an arbitrary path. They deliberately
// carry no site or path key: the site they belong to is the resource holding
// them, and the path is the site root.
type webSiteDirectoryBrowsingSchemaKeys struct {
	Key     string
	Enabled string
}

type webSiteHttpRedirectSchemaKeys struct {
	Key              string
	Enabled          string
	Destination      string
	ExactDestination string
	ChildOnly        string
	HttpResponseCode string
}

type webSiteAuthenticationSchemaKeys struct {
	Key          string
	AnonymousKey string
	Anonymous    authenticationAnonymousSchemaKeys
	WindowsKey   string
	Windows      authenticationWindowsSchemaKeys
	BasicKey     string
	Basic        authenticationBasicSchemaKeys
}

type webSiteCustomHeaderSchemaKeys struct {
	Key   string
	Name  string
	Value string
}

type webSiteBindingSchemaKeys struct {
	Key                   string
	Protocol              string
	Ip                    string
	Port                  string
	HostHeader            string
	CertificateThumbprint string
	CertificateStoreName  string
	RequireSni            string
}

type traceFailedRequestsLoggingSchemaKeys struct {
	Key         string
	Enabled     string
	Directory   string
	MaxLogFiles string
}

type hstsSchemaKeys struct {
	Key                 string
	Enabled             string
	MaxAge              string
	IncludeSubDomains   string
	Preload             string
	RedirectHttpToHttps string
}

var webSiteSchema = webSiteSchemaKeys{
	Id:                  "id",
	Name:                "name",
	ApplicationPoolName: "application_pool_name",
	State:               "state",
	PhysicalPath:        "physical_path",
	Username:            "username",
	Password:            "password",
	BindingSchema: webSiteBindingSchemaKeys{
		Key:                   "binding",
		Protocol:              "protocol",
		Ip:                    "ip",
		Port:                  "port",
		HostHeader:            "host_header",
		CertificateThumbprint: "certificate_thumbprint",
		CertificateStoreName:  "certificate_store_name",
		RequireSni:            "require_sni",
	},
	TraceFailedRequestsLoggingSchema: traceFailedRequestsLoggingSchemaKeys{
		Key:         "trace_failed_requests_logging",
		Enabled:     "enabled",
		Directory:   "directory",
		MaxLogFiles: "max_log_files",
	},
	HstsSchema: hstsSchemaKeys{
		Key:                 "hsts",
		Enabled:             "enabled",
		MaxAge:              "max_age",
		IncludeSubDomains:   "include_subdomains",
		Preload:             "preload",
		RedirectHttpToHttps: "redirect_http_to_https",
	},
	DirectoryBrowsingSchema: webSiteDirectoryBrowsingSchemaKeys{
		Key:     "directory_browsing",
		Enabled: "enabled",
	},
	HttpRedirectSchema: webSiteHttpRedirectSchemaKeys{
		Key:              "http_redirect",
		Enabled:          "enabled",
		Destination:      "destination",
		ExactDestination: "exact_destination",
		ChildOnly:        "child_only",
		HttpResponseCode: "http_response_code",
	},
	AuthenticationSchema: webSiteAuthenticationSchemaKeys{
		Key:          "authentication",
		AnonymousKey: "anonymous",
		Anonymous: authenticationAnonymousSchemaKeys{
			Enabled:  "enabled",
			Username: "username",
			Password: "password",
		},
		WindowsKey: "windows",
		Windows: authenticationWindowsSchemaKeys{
			Enabled: "enabled",
		},
		BasicKey: "basic",
		Basic: authenticationBasicSchemaKeys{
			Enabled:            "enabled",
			DefaultLogonDomain: "default_logon_domain",
			Realm:              "realm",
		},
	},
	DefaultDocumentSchema: defaultDocumentSchema,
	CustomHeaderSchema: webSiteCustomHeaderSchemaKeys{
		Key:   "custom_header",
		Name:  "name",
		Value: "value",
	},
}

// An FTP site is a site like any other to IIS - same IIS:\Sites collection,
// same bindings, same physical path - so the keys it shares with iis_web_site
// are spelled the same way. Everything below `binding` describes the
// <ftpServer> element, which only an FTP site has, and so is named after the
// IIS configuration element it configures rather than after the site.
type ftpSiteSchemaKeys struct {
	Id                    string
	Name                  string
	State                 string
	PhysicalPath          string
	Username              string
	Password              string
	ServerAutoStart       string
	AllowUtf8             string
	BindingSchema         ftpBindingSchemaKeys
	SslSchema             ftpSslSchemaKeys
	AuthenticationSchema  ftpAuthenticationSchemaKeys
	AuthorizationSchema   ftpAuthorizationSchemaKeys
	UserIsolationSchema   ftpUserIsolationSchemaKeys
	ConnectionsSchema     ftpConnectionsSchemaKeys
	MessagesSchema        ftpMessagesSchemaKeys
	FileHandlingSchema    ftpFileHandlingSchemaKeys
	FirewallSupportSchema ftpFirewallSupportSchemaKeys
}

type ftpBindingSchemaKeys struct {
	Key        string
	Ip         string
	Port       string
	HostHeader string
}

type ftpSslSchemaKeys struct {
	Key                   string
	ControlChannelPolicy  string
	DataChannelPolicy     string
	CertificateThumbprint string
	CertificateStoreName  string
	RequireSsl128         string
}

type ftpAuthenticationSchemaKeys struct {
	Key                  string
	AnonymousKey         string
	Anonymous            ftpAnonymousAuthenticationSchemaKeys
	BasicKey             string
	Basic                ftpBasicAuthenticationSchemaKeys
	ClientCertificateKey string
	ClientCertificate    ftpClientCertificateAuthenticationSchemaKeys
}

type ftpAnonymousAuthenticationSchemaKeys struct {
	Enabled            string
	Username           string
	Password           string
	DefaultLogonDomain string
	LogonMethod        string
}

type ftpBasicAuthenticationSchemaKeys struct {
	Enabled            string
	DefaultLogonDomain string
	LogonMethod        string
}

type ftpClientCertificateAuthenticationSchemaKeys struct {
	Enabled string
}

type ftpAuthorizationSchemaKeys struct {
	Key         string
	AccessType  string
	Users       string
	Roles       string
	Permissions string
}

type ftpUserIsolationSchemaKeys struct {
	Key  string
	Mode string
}

type ftpConnectionsSchemaKeys struct {
	Key                    string
	MaxConnections         string
	ControlChannelTimeout  string
	DataChannelTimeout     string
	UnauthenticatedTimeout string
	MinBytesPerSecond      string
	MaxBandwidth           string
	ResetOnMaxConnections  string
	ServerListenBacklog    string
}

type ftpMessagesSchemaKeys struct {
	Key                      string
	Banner                   string
	Greeting                 string
	Exit                     string
	MaxClients               string
	SuppressDefaultBanner    string
	AllowLocalDetailedErrors string
	ExpandVariables          string
}

type ftpFileHandlingSchemaKeys struct {
	Key                        string
	KeepPartialUploads         string
	AllowReplaceOnRename       string
	AllowReadUploadsInProgress string
}

type ftpFirewallSupportSchemaKeys struct {
	Key                string
	ExternalIp4Address string
}

var ftpSiteSchema = ftpSiteSchemaKeys{
	Id:              "id",
	Name:            "name",
	State:           "state",
	PhysicalPath:    "physical_path",
	Username:        "username",
	Password:        "password",
	ServerAutoStart: "server_auto_start",
	AllowUtf8:       "allow_utf8",
	BindingSchema: ftpBindingSchemaKeys{
		Key:        "binding",
		Ip:         "ip",
		Port:       "port",
		HostHeader: "host_header",
	},
	SslSchema: ftpSslSchemaKeys{
		Key:                   "ssl",
		ControlChannelPolicy:  "control_channel_policy",
		DataChannelPolicy:     "data_channel_policy",
		CertificateThumbprint: "certificate_thumbprint",
		CertificateStoreName:  "certificate_store_name",
		RequireSsl128:         "require_ssl128",
	},
	AuthenticationSchema: ftpAuthenticationSchemaKeys{
		Key:          "authentication",
		AnonymousKey: "anonymous",
		Anonymous: ftpAnonymousAuthenticationSchemaKeys{
			Enabled:            "enabled",
			Username:           "username",
			Password:           "password",
			DefaultLogonDomain: "default_logon_domain",
			LogonMethod:        "logon_method",
		},
		BasicKey: "basic",
		Basic: ftpBasicAuthenticationSchemaKeys{
			Enabled:            "enabled",
			DefaultLogonDomain: "default_logon_domain",
			LogonMethod:        "logon_method",
		},
		ClientCertificateKey: "client_certificate",
		ClientCertificate: ftpClientCertificateAuthenticationSchemaKeys{
			Enabled: "enabled",
		},
	},
	AuthorizationSchema: ftpAuthorizationSchemaKeys{
		Key:         "authorization",
		AccessType:  "access_type",
		Users:       "users",
		Roles:       "roles",
		Permissions: "permissions",
	},
	UserIsolationSchema: ftpUserIsolationSchemaKeys{
		Key:  "user_isolation",
		Mode: "mode",
	},
	ConnectionsSchema: ftpConnectionsSchemaKeys{
		Key:                    "connections",
		MaxConnections:         "max_connections",
		ControlChannelTimeout:  "control_channel_timeout",
		DataChannelTimeout:     "data_channel_timeout",
		UnauthenticatedTimeout: "unauthenticated_timeout",
		MinBytesPerSecond:      "min_bytes_per_second",
		MaxBandwidth:           "max_bandwidth",
		ResetOnMaxConnections:  "reset_on_max_connections",
		ServerListenBacklog:    "server_listen_backlog",
	},
	MessagesSchema: ftpMessagesSchemaKeys{
		Key:                      "messages",
		Banner:                   "banner",
		Greeting:                 "greeting",
		Exit:                     "exit",
		MaxClients:               "max_clients",
		SuppressDefaultBanner:    "suppress_default_banner",
		AllowLocalDetailedErrors: "allow_local_detailed_errors",
		ExpandVariables:          "expand_variables",
	},
	FileHandlingSchema: ftpFileHandlingSchemaKeys{
		Key:                        "file_handling",
		KeepPartialUploads:         "keep_partial_uploads",
		AllowReplaceOnRename:       "allow_replace_on_rename",
		AllowReadUploadsInProgress: "allow_read_uploads_in_progress",
	},
	FirewallSupportSchema: ftpFirewallSupportSchemaKeys{
		Key:                "firewall_support",
		ExternalIp4Address: "external_ip4_address",
	},
}

type webApplicationSchemaKeys struct {
	Id                    string
	Path                  string
	Name                  string
	PhysicalPath          string
	Site                  string
	ApplicationPoolName   string
	DefaultDocumentSchema defaultDocumentSchemaKeys
}

var webAppSchema = webApplicationSchemaKeys{
	Id:                    "id",
	Path:                  "path",
	Name:                  "name",
	PhysicalPath:          "physical_path",
	Site:                  "web_site_name",
	ApplicationPoolName:   "application_pool_name",
	DefaultDocumentSchema: defaultDocumentSchema,
}

type virtualDirectorySchemaKeys struct {
	Id              string
	Name            string
	PhysicalPath    string
	Username        string
	Password        string
	Site            string
	ApplicationPath string
}

var virtualDirectorySchema = virtualDirectorySchemaKeys{
	Id:              "id",
	Name:            "name",
	PhysicalPath:    "physical_path",
	Username:        "username",
	Password:        "password",
	Site:            "web_site_name",
	ApplicationPath: "application_path",
}

type authenticationSchemaKeys struct {
	Id           string
	Site         string
	Path         string
	AnonymousKey string
	Anonymous    authenticationAnonymousSchemaKeys
	WindowsKey   string
	Windows      authenticationWindowsSchemaKeys
	BasicKey     string
	Basic        authenticationBasicSchemaKeys
}

type authenticationAnonymousSchemaKeys struct {
	Enabled  string
	Username string
	Password string
}

type authenticationWindowsSchemaKeys struct {
	Enabled string
}

type authenticationBasicSchemaKeys struct {
	Enabled            string
	DefaultLogonDomain string
	Realm              string
}

var authenticationSchema = authenticationSchemaKeys{
	Id:           "id",
	Site:         "web_site_name",
	Path:         "path",
	AnonymousKey: "anonymous",
	Anonymous: authenticationAnonymousSchemaKeys{
		Enabled:  "enabled",
		Username: "username",
		Password: "password",
	},
	WindowsKey: "windows",
	Windows: authenticationWindowsSchemaKeys{
		Enabled: "enabled",
	},
	BasicKey: "basic",
	Basic: authenticationBasicSchemaKeys{
		Enabled:            "enabled",
		DefaultLogonDomain: "default_logon_domain",
		Realm:              "realm",
	},
}

type httpRedirectSchemaKeys struct {
	Id               string
	Site             string
	Path             string
	Enabled          string
	Destination      string
	ExactDestination string
	ChildOnly        string
	HttpResponseCode string
}

var httpRedirectSchema = httpRedirectSchemaKeys{
	Id:               "id",
	Site:             "web_site_name",
	Path:             "path",
	Enabled:          "enabled",
	Destination:      "destination",
	ExactDestination: "exact_destination",
	ChildOnly:        "child_only",
	HttpResponseCode: "http_response_code",
}

type customHeaderSchemaKeys struct {
	Id    string
	Site  string
	Path  string
	Name  string
	Value string
}

var customHeaderSchema = customHeaderSchemaKeys{
	Id:    "id",
	Site:  "web_site_name",
	Path:  "path",
	Name:  "name",
	Value: "value",
}

type directoryBrowsingSchemaKeys struct {
	Id      string
	Site    string
	Path    string
	Enabled string
}

var directoryBrowsingSchema = directoryBrowsingSchemaKeys{
	Id:      "id",
	Site:    "web_site_name",
	Path:    "path",
	Enabled: "enabled",
}

// default_document is the same nested block wherever it appears, since IIS
// configures the section per location: at the server level, and at the site,
// application or URL level below it (see the <defaultDocument> configuration
// reference). It carries no site or path key of its own - the location is the
// resource holding the block.
//
// Every resource that declares the block takes its keys from here, so the
// names are defined once and read as webSiteSchema.DefaultDocumentSchema or
// webAppSchema.DefaultDocumentSchema at the call site.
type defaultDocumentSchemaKeys struct {
	Key   string
	Value string
}

var defaultDocumentSchema = defaultDocumentSchemaKeys{
	Key:   "default_document",
	Value: "value",
}
