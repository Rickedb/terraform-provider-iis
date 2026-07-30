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
}

type webApplicationSchemaKeys struct {
	Id                  string
	Path                string
	Name                string
	PhysicalPath        string
	Site                string
	ApplicationPoolName string
}

var webAppSchema = webApplicationSchemaKeys{
	Id:                  "id",
	Path:                "path",
	Name:                "name",
	PhysicalPath:        "physical_path",
	Site:                "web_site_name",
	ApplicationPoolName: "application_pool_name",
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

type defaultDocumentSchemaKeys struct {
	Id    string
	Site  string
	Path  string
	Value string
}

var defaultDocumentSchema = defaultDocumentSchemaKeys{
	Id:    "id",
	Site:  "web_site_name",
	Path:  "path",
	Value: "value",
}
