package agent

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type WebSite struct {
	Id                         string `json:"id"`
	Name                       string `json:"name"`
	State                      string `json:"state"`
	PhysicalPath               string `json:"physicalPath"`
	Username                   string `json:"username"`
	Password                   string `json:"password"`
	Bindings                   []Binding
	TraceFailedRequestsLogging TraceFailedRequestsLogging `json:"traceFailedRequestsLogging"`
	Hsts                       Hsts                       `json:"hsts"`
	ApplicationPoolName        string
}

type Binding struct {
	Protocol              string
	HostHeader            string
	Ip                    string
	Port                  int
	CertificateThumbprint string
	CertificateStoreName  string
	RequireSni            bool
}

type TraceFailedRequestsLogging struct {
	Enabled     bool   `json:"enabled"`
	Directory   string `json:"directory"`
	MaxLogFiles int    `json:"maxLogFiles"`
}

type Hsts struct {
	Enabled             bool `json:"enabled"`
	MaxAge              int  `json:"max-age"`
	IncludeSubDomains   bool `json:"includeSubDomains"`
	Preload             bool `json:"preload"`
	RedirectHttpToHttps bool `json:"redirectHttpToHttps"`
}

type bindingInformationResponse struct {
	Ip         string
	Port       int
	HostHeader string
}

type websiteResponse struct {
	Id              int             `json:"id"`
	Name            string          `json:"name"`
	ServerAutoStart bool            `json:"serverAutoStart"`
	State           string          `json:"state"`
	PhysicalPath    string          `json:"physicalPath"`
	Username        string          `json:"username"`
	Password        string          `json:"password"`
	Bindings        bindingResponse `json:"bindings"`
	ApplicationPool string          `json:"applicationPool"`

	TraceFailedRequestsLogging TraceFailedRequestsLogging `json:"traceFailedRequestsLogging"`
	Hsts                       Hsts                       `json:"hsts"`
}

type bindingResponse struct {
	Collection []bindingCollectionItemResponse
}

type bindingCollectionItemResponse struct {
	Protocol             string                     `json:"protocol"`
	BindingInformation   bindingInformationResponse `json:"bindingInformation"`
	SslFlags             sslFlagsResponse           `json:"sslFlags"`
	CertificateHash      certificateHashResponse    `json:"certificateHash"`
	CertificateStoreName string                     `json:"certificateStoreName"`
}

const (
	// defaultCertificateStoreName is the store IIS itself defaults to for an
	// HTTPS binding whose certificate store was not spelled out.
	defaultCertificateStoreName = "My"

	// sslFlagSni is the bit IIS sets in a binding's sslFlags to mark it as
	// requiring Server Name Indication.
	sslFlagSni = 1
)

func (client Client) GetWebSite(name string) (*WebSite, error) {
	var response websiteResponse
	var sb strings.Builder
	sb.WriteString(`Import-Module WebAdministration;`)
	sb.WriteString(fmt.Sprintf("Get-Website -Name %s | ConvertTo-Json -Compress", psQuote(name)))
	//command := fmt.Sprintf("Get-Website -Name %s | ConvertTo-Json -Compress", psQuote(name))
	command := sb.String()
	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("web site '%s' could not be found at the host", name)
	}

	json.Unmarshal(*bytes, &response)
	webSite := mapWebSite(&response)
	return webSite, nil
}

func (client Client) CreateWebSite(webSite WebSite) (*WebSite, error) {
	physicalPath := strings.ReplaceAll(webSite.PhysicalPath, "/", `\`)

	// The site must be bound to its application pool by New-Website itself,
	// otherwise IIS creates an implicit pool named after the site and leaves it
	// behind once the site is reassigned to the configured one.
	appPool := ""
	if webSite.ApplicationPoolName != "" {
		appPool = fmt.Sprintf(" -ApplicationPool %s", psQuote(webSite.ApplicationPoolName))
	}

	command := fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
            New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
        }
		New-Website -Name %s -PhysicalPath $path%s%s;
	`, psQuote(physicalPath), psQuote(webSite.Name), appPool, newWebSiteBindingArgs(webSite.Bindings))
	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	err = client.updateWebSite(webSite)
	if err != nil {
		if deleteErr := client.DeleteWebSite(webSite.Name); deleteErr != nil {
			return nil, fmt.Errorf("%w (rolling back web site '%s' also failed: %v)", err, webSite.Name, deleteErr)
		}
		return nil, err
	}

	return client.GetWebSite(webSite.Name)
}

func (client Client) UpdateWebSite(webSite WebSite) error {
	existingWebSite, err := client.GetWebSite(webSite.Name)
	if err != nil {
		return err
	}

	err = client.updateWebSite(webSite)
	if err != nil {
		client.updateWebSite(*existingWebSite)
		return err
	}

	return nil
}

func (client Client) updateWebSite(webSite WebSite) error {
	var sb strings.Builder
	physicalPath := strings.ReplaceAll(webSite.PhysicalPath, "/", `\`)
	sb.WriteString(`Import-Module WebAdministration;`)
	sb.WriteString(fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
            New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
        }
	`, psQuote(physicalPath)))

	path := psQuote(fmt.Sprintf(`IIS:\Sites\%s`, webSite.Name))
	setProp := fmt.Sprintf(`Set-ItemProperty -Path %s`, path)
	sb.WriteString(fmt.Sprintf(`%s -Name applicationPool -Value %s;`, setProp, psQuote(webSite.ApplicationPoolName)))
	sb.WriteString(fmt.Sprintf(`%s -Name physicalPath -Value $path;`, setProp))
	sb.WriteString(fmt.Sprintf(`%s -Name userName -Value %s;`, setProp, psQuote(webSite.Username)))
	sb.WriteString(fmt.Sprintf(`%s -Name password -Value %s;`, setProp, psQuote(webSite.Password)))
	sb.WriteString(fmt.Sprintf(`%s -Name traceFailedRequestsLogging.enabled -Value %s;`, setProp, psQuote(toPascalCase(webSite.TraceFailedRequestsLogging.Enabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name traceFailedRequestsLogging.directory -Value %s;`, setProp, psQuote(webSite.TraceFailedRequestsLogging.Directory)))
	sb.WriteString(fmt.Sprintf(`%s -Name traceFailedRequestsLogging.maxLogFiles -Value %d;`, setProp, webSite.TraceFailedRequestsLogging.MaxLogFiles))
	sb.WriteString(fmt.Sprintf(`%s -Name hsts.enabled -Value %s;`, setProp, psQuote(toPascalCase(webSite.Hsts.Enabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name 'hsts.max-age' -Value %d;`, setProp, webSite.Hsts.MaxAge))
	sb.WriteString(fmt.Sprintf(`%s -Name hsts.includeSubDomains -Value %s;`, setProp, psQuote(toPascalCase(webSite.Hsts.IncludeSubDomains))))
	sb.WriteString(fmt.Sprintf(`%s -Name hsts.preload -Value %s;`, setProp, psQuote(toPascalCase(webSite.Hsts.Preload))))
	sb.WriteString(fmt.Sprintf(`%s -Name hsts.redirectHttpToHttps -Value %s;`, setProp, psQuote(toPascalCase(webSite.Hsts.RedirectHttpToHttps))))

	siteName := psQuote(webSite.Name)
	if len(webSite.Bindings) > 0 {
		bindings, err := psBindingCollection(webSite.Bindings)
		if err != nil {
			return err
		}
		sb.WriteString(fmt.Sprintf(`%s -Name bindings -Value %s;`, setProp, bindings))
	}

	// Certificates are bound after the collection has been written, so that the
	// sslFlags each binding was created with are already in place: IIS only
	// accepts a certificate for a host header once the binding is marked as
	// requiring SNI.
	for _, binding := range webSite.Bindings {
		if !isHttpsBinding(binding) || binding.CertificateThumbprint == "" {
			continue
		}

		sb.WriteString(fmt.Sprintf(`
			(Get-WebBinding -Name %s -Port %d -IPAddress %s -HostHeader %s -Protocol 'https').AddSslCertificate(%s, %s);`,
			siteName, binding.Port, psQuote(bindingIp(binding)), psQuote(binding.HostHeader),
			psQuote(binding.CertificateThumbprint), psQuote(certificateStoreName(binding.CertificateStoreName))))
	}

	command := sb.String()
	_, err := client.Execute(command)
	if err != nil {
		return err
	}

	return nil
}

func (client Client) DeleteWebSite(webSiteName string) error {
	_, err := client.Execute(fmt.Sprintf("Remove-Website -Name %s", psQuote(webSiteName)))
	if err != nil {
		return err
	}

	return nil
}

// newWebSiteBindingArgs renders the New-Website arguments describing the
// site's first binding.
//
// A site can never exist without at least one binding, so New-Website always
// creates one: left to itself it picks *:80:, which collides with the Default
// Web Site on a stock IIS install and would have to be replaced right after.
// Creating the site straight on its first configured binding avoids both. The
// rest of the bindings - and this one's SSL settings - are applied by the
// updateWebSite call that follows.
func newWebSiteBindingArgs(bindings []Binding) string {
	if len(bindings) == 0 {
		return ""
	}

	binding := bindings[0]
	var sb strings.Builder
	if binding.Port > 0 {
		sb.WriteString(fmt.Sprintf(" -Port %d", binding.Port))
	}
	// New-Website already binds every unassigned address by default, and not
	// every version of the cmdlet accepts "*" spelled out.
	if binding.Ip != "" && binding.Ip != "*" {
		sb.WriteString(fmt.Sprintf(" -IPAddress %s", psQuote(binding.Ip)))
	}
	if binding.HostHeader != "" {
		sb.WriteString(fmt.Sprintf(" -HostHeader %s", psQuote(binding.HostHeader)))
	}
	if isHttpsBinding(binding) {
		sb.WriteString(" -Ssl")
	}

	return sb.String()
}

// psBindingCollection renders the bindings as a PowerShell array of hashtables,
// to be assigned to the site's "bindings" property in a single Set-ItemProperty.
//
// The collection has to be replaced wholesale rather than emptied and refilled:
// IIS refuses to leave a site without any binding, so removing them one by one
// always leaves the last one behind, and that leftover then lingers alongside
// whatever is added afterwards. Assigning the whole collection at once has no
// such intermediate state, and is applied as a single configuration change.
func psBindingCollection(bindings []Binding) (string, error) {
	items := make([]string, 0, len(bindings))
	seen := make(map[string]struct{}, len(bindings))
	for _, binding := range bindings {
		protocol := strings.ToLower(binding.Protocol)
		if protocol == "" {
			protocol = "http"
		}

		information := bindingInformation(binding)
		key := protocol + " " + strings.ToLower(information)
		if _, duplicated := seen[key]; duplicated {
			return "", fmt.Errorf("duplicate %s binding '%s': a site can only bind a given protocol, IP address, port and host header combination once", protocol, information)
		}
		seen[key] = struct{}{}

		item := fmt.Sprintf("@{protocol=%s;bindingInformation=%s", psQuote(protocol), psQuote(information))
		if isHttpsBinding(binding) && binding.RequireSni {
			item += fmt.Sprintf(";sslFlags=%d", sslFlagSni)
		}
		items = append(items, item+"}")
	}

	return "@(" + strings.Join(items, ",") + ")", nil
}

// bindingInformation renders a binding the way IIS stores it in
// applicationHost.config: "<ip>:<port>:<host header>".
func bindingInformation(binding Binding) string {
	return fmt.Sprintf("%s:%d:%s", bindingIp(binding), binding.Port, binding.HostHeader)
}

func bindingIp(binding Binding) string {
	if binding.Ip == "" {
		return "*"
	}

	return binding.Ip
}

func isHttpsBinding(binding Binding) bool {
	return strings.EqualFold(binding.Protocol, "https")
}

func certificateStoreName(storeName string) string {
	if storeName == "" {
		return defaultCertificateStoreName
	}

	return storeName
}

func mapWebSite(response *websiteResponse) *WebSite {
	bindings := []Binding{}
	for _, binding := range response.Bindings.Collection {
		bindings = append(bindings, Binding{
			Protocol:              binding.Protocol,
			Ip:                    binding.BindingInformation.Ip,
			Port:                  binding.BindingInformation.Port,
			HostHeader:            binding.BindingInformation.HostHeader,
			CertificateThumbprint: string(binding.CertificateHash),
			CertificateStoreName:  certificateStoreName(binding.CertificateStoreName),
			RequireSni:            int(binding.SslFlags)&sslFlagSni != 0,
		})
	}
	return &WebSite{
		Id:                         strconv.Itoa(response.Id),
		Name:                       response.Name,
		State:                      response.State,
		PhysicalPath:               response.PhysicalPath,
		Username:                   response.Username,
		Password:                   response.Password,
		Bindings:                   bindings,
		TraceFailedRequestsLogging: response.TraceFailedRequestsLogging,
		Hsts:                       response.Hsts,
		ApplicationPoolName:        response.ApplicationPool,
	}
}

func (binding *bindingInformationResponse) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	splitted := strings.Split(str, ":")
	port, err := strconv.Atoi(splitted[1])
	if err != nil {
		return err
	}

	binding.Ip = splitted[0]
	binding.Port = port
	if len(splitted) > 2 {
		binding.HostHeader = splitted[2]
	}

	return nil
}

// sslFlagsResponse is a binding's sslFlags attribute. IIS reports it as a
// number, but how ConvertTo-Json renders a configuration attribute varies with
// the PowerShell version on the host, so a string is accepted too. Anything
// else is read as "no flags" rather than failing the whole site read over an
// attribute only HTTPS bindings care about.
type sslFlagsResponse int

func (flags *sslFlagsResponse) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err == nil {
		*flags = sslFlagsResponse(number)
		return nil
	}

	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		if number, err := strconv.Atoi(text); err == nil {
			*flags = sslFlagsResponse(number)
		}
	}

	return nil
}

// certificateHashResponse is the thumbprint of the certificate bound to an
// HTTPS binding, which IIS reports as the raw bytes of the hash. It is read as
// the hexadecimal thumbprint that the binding was configured with, so that what
// is read back can be compared against the configured value. Same as
// sslFlagsResponse, an unexpected shape is read as "no certificate" instead of
// failing the site read.
type certificateHashResponse string

func (hash *certificateHashResponse) UnmarshalJSON(data []byte) error {
	var bytes []int
	if err := json.Unmarshal(data, &bytes); err == nil {
		var sb strings.Builder
		for _, b := range bytes {
			sb.WriteString(fmt.Sprintf("%02X", byte(b)))
		}
		*hash = certificateHashResponse(sb.String())
		return nil
	}

	// A host that hands back the thumbprint already formatted, rather than the
	// bytes behind it. Anything that is not a thumbprint - such as a byte array
	// the host stringified instead of serializing - is discarded.
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		text = strings.ToUpper(strings.ReplaceAll(text, " ", ""))
		if isHexadecimal(text) {
			*hash = certificateHashResponse(text)
		}
	}

	return nil
}

func isHexadecimal(value string) bool {
	if value == "" || len(value)%2 != 0 {
		return false
	}

	for _, r := range value {
		isDigit := r >= '0' && r <= '9'
		isHexLetter := r >= 'A' && r <= 'F'
		if !isDigit && !isHexLetter {
			return false
		}
	}

	return true
}

// The WebAdministration cmdlets only ever report a location's *effective*
// configuration, with everything inherited from applicationHost.config merged
// in: a site that declares no default documents of its own still reads back
// Default.htm, index.html and the rest, and every site reads back the
// X-Powered-By custom header. Terraform has to manage exactly what the
// configuration declares and nothing else, so a read that populated state
// from the effective collection would report entries nobody asked for and
// offer to delete them on the next plan.
//
// Microsoft.Web.Administration exposes what the cmdlets do not:
// ConfigurationElement.IsLocallyStored says whether an entry belongs to this
// location or to a parent. These collection reads go through MWA for that one
// property; the writes stay on the cmdlets the rest of the provider uses.
const mwaPreamble = `
	[void][System.Reflection.Assembly]::LoadFrom("$env:windir\system32\inetsrv\Microsoft.Web.Administration.dll");
	$serverManager = New-Object Microsoft.Web.Administration.ServerManager;
`

// mwaVirtualPath maps a resource path onto the virtual path
// ServerManager.GetWebConfiguration expects, which is rooted rather than bare:
// "/" for the site root, "/app" for an application below it.
func mwaVirtualPath(path string) string {
	return "/" + trimSlashes(path)
}

// localCollectionQuery builds a script that reports the locally declared
// entries of one configuration collection as a JSON array.
//
// ConvertTo-Json is given the array through -InputObject rather than the
// pipeline because the pipeline unwraps a one-element array into a bare
// object, which would not unmarshal into a slice.
func localCollectionQuery(site string, path string, section string, collection string, properties ...string) string {
	fields := make([]string, 0, len(properties))
	for _, property := range properties {
		fields = append(fields, fmt.Sprintf(`%[1]s = $_['%[1]s']`, property))
	}

	return fmt.Sprintf(`%[1]s
		$collection = $serverManager.GetWebConfiguration(%[2]s, %[3]s).GetSection('%[4]s').GetCollection('%[5]s');
		$local = @($collection | Where-Object { $_.IsLocallyStored } | ForEach-Object { [PSCustomObject]@{ %[6]s } });
		ConvertTo-Json -InputObject $local -Compress;
	`, mwaPreamble, psQuote(site), psQuote(mwaVirtualPath(path)), section, collection, strings.Join(fields, "; "))
}

// Section names as IIS knows them, for the sections a site can configure at
// its root. DirectoryBrowseSection and the rest are exported so the provider
// can ask about them by name without restating the strings.
const (
	DirectoryBrowseSection         = "system.webServer/directoryBrowse"
	HttpRedirectSection            = "system.webServer/httpRedirect"
	AnonymousAuthenticationSection = "system.webServer/security/authentication/anonymousAuthentication"
	WindowsAuthenticationSection   = "system.webServer/security/authentication/windowsAuthentication"
	BasicAuthenticationSection     = "system.webServer/security/authentication/basicAuthentication"
)

// LocallyStoredSections reports, for each named section, whether the given
// location declares it rather than inheriting it from a parent.
//
// This is what makes import faithful: every one of these sections reads back a
// value whether or not the site has an opinion about it, so without this an
// imported site would claim to configure sections it merely inherits. A
// section that cannot be read at this level at all - one the server locks
// down - is reported as not locally stored rather than failing the read.
func (client Client) LocallyStoredSections(site string, path string, sections ...string) (map[string]bool, error) {
	names := make([]string, 0, len(sections))
	for _, section := range sections {
		names = append(names, psQuote(section))
	}

	command := fmt.Sprintf(`%[1]s
		$configuration = $serverManager.GetWebConfiguration(%[2]s, %[3]s);
		$result = [ordered]@{};
		foreach ($name in @(%[4]s)) {
			try { $result[$name] = [bool]$configuration.GetSection($name).IsLocallyStored }
			catch { $result[$name] = $false }
		}
		ConvertTo-Json -InputObject $result -Compress;
	`, mwaPreamble, psQuote(site), psQuote(mwaVirtualPath(path)), strings.Join(names, ", "))

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	var stored map[string]bool
	if err := json.Unmarshal(*bytes, &stored); err != nil {
		return nil, fmt.Errorf("could not read which sections '%s/%s' declares: %w", site, path, err)
	}

	return stored, nil
}

func defaultDocumentPSPath(site string, path string) string {
	return authenticationPSPath(site, path)
}

// ListDefaultDocuments returns the default documents the given location
// declares itself, in the order IIS serves them. Documents inherited from a
// parent are left out.
func (client Client) ListDefaultDocuments(site string, path string) ([]string, error) {
	command := localCollectionQuery(site, path, "system.webServer/defaultDocument", "files", "value")

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	var entries []struct {
		Value string `json:"value"`
	}
	if err := json.Unmarshal(*bytes, &entries); err != nil {
		return nil, fmt.Errorf("could not read the default documents of '%s/%s': %w", site, path, err)
	}

	values := make([]string, 0, len(entries))
	for _, entry := range entries {
		values = append(values, entry.Value)
	}

	return values, nil
}

// SetDefaultDocuments makes the locally declared default documents of the
// given location exactly the given list, in the given order, without
// disturbing the ones it inherits.
//
// The list is rewritten wholesale rather than diffed because the order is
// what decides which document IIS serves, and there is no cmdlet that moves
// an existing entry. Each Add is given an explicit -AtIndex: left to itself
// Add-WebConfigurationProperty puts a new entry at the *front* of this
// collection, so adding a list in order would store it reversed.
func (client Client) SetDefaultDocuments(site string, path string, values []string) error {
	current, err := client.ListDefaultDocuments(site, path)
	if err != nil {
		return err
	}

	if equalStrings(current, values) {
		return nil
	}

	psPath := psQuote(defaultDocumentPSPath(site, path))
	var script strings.Builder
	for _, value := range current {
		script.WriteString(fmt.Sprintf(
			"Remove-WebConfigurationProperty -Filter \"/system.webServer/defaultDocument/files\" -PSPath %s -Name \".\" -AtElement @{value='%s'};\n",
			psPath, xpathEscape(value)))
	}
	for index, value := range values {
		script.WriteString(fmt.Sprintf(
			"Add-WebConfigurationProperty -Filter \"/system.webServer/defaultDocument/files\" -PSPath %s -Name \".\" -Value @{value=%s} -AtIndex %d;\n",
			psPath, psQuote(value), index))
	}

	_, err = client.Execute(script.String())
	return err
}

// ListCustomHeaders returns the custom headers the given location declares
// itself, leaving out the ones it inherits.
func (client Client) ListCustomHeaders(site string, path string) ([]CustomHeader, error) {
	command := localCollectionQuery(site, path, "system.webServer/httpProtocol", "customHeaders", "name", "value")

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	var headers []CustomHeader
	if err := json.Unmarshal(*bytes, &headers); err != nil {
		return nil, fmt.Errorf("could not read the custom headers of '%s/%s': %w", site, path, err)
	}

	for index := range headers {
		headers[index].Site = site
		headers[index].Path = path
	}

	return headers, nil
}

// SetCustomHeaders makes the locally declared custom headers of the given
// location exactly the given set, without disturbing the ones it inherits.
func (client Client) SetCustomHeaders(site string, path string, headers []CustomHeader) error {
	current, err := client.ListCustomHeaders(site, path)
	if err != nil {
		return err
	}

	if equalCustomHeaders(current, headers) {
		return nil
	}

	psPath := psQuote(customHeaderPSPath(site, path))
	var script strings.Builder
	for _, header := range current {
		script.WriteString(fmt.Sprintf(
			"Remove-WebConfigurationProperty -Filter \"/system.webServer/httpProtocol/customHeaders\" -PSPath %s -Name \".\" -AtElement @{name='%s'};\n",
			psPath, xpathEscape(header.Name)))
	}
	for _, header := range headers {
		script.WriteString(fmt.Sprintf(
			"Add-WebConfigurationProperty -Filter \"/system.webServer/httpProtocol/customHeaders\" -PSPath %s -Name \".\" -Value @{name=%s;value=%s};\n",
			psPath, psQuote(header.Name), psQuote(header.Value)))
	}

	_, err = client.Execute(script.String())
	return err
}

func equalStrings(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// equalCustomHeaders compares two header sets without regard to order, which
// is what IIS does: a custom header is identified by its name alone.
func equalCustomHeaders(left []CustomHeader, right []CustomHeader) bool {
	if len(left) != len(right) {
		return false
	}

	byName := make(map[string]string, len(left))
	for _, header := range left {
		byName[header.Name] = header.Value
	}
	for _, header := range right {
		value, ok := byName[header.Name]
		if !ok || value != header.Value {
			return false
		}
	}

	return true
}
