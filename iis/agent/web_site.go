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

	command := fmt.Sprintf(`%s
		New-Website -Name %s -PhysicalPath $path%s%s;
	`, ensurePhysicalPathScript(physicalPath), psQuote(webSite.Name), appPool, newWebSiteBindingArgs(webSite.Bindings))
	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	err = client.updateWebSite(webSite)
	if err != nil {
		if deleteErr := client.removeWebSite(webSite.Name); deleteErr != nil {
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
	sb.WriteString(ensurePhysicalPathScript(physicalPath))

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

// DeleteWebSite removes the site and the content directory it points at.
//
// The directory is read from IIS before the site goes, rather than taken from
// the caller, so that what is deleted is what the site actually pointed at -
// including when it was moved outside Terraform. removePhysicalPathScript
// decides what is safe to remove.
func (client Client) DeleteWebSite(webSiteName string) error {
	command := fmt.Sprintf(`Import-Module WebAdministration;
		%s
		Remove-Website -Name %s;
		%s
	`, sitePhysicalPathScript(webSitePSPath(webSiteName)), psQuote(webSiteName), removePhysicalPathScript())

	_, err := client.Execute(command)
	return err
}

// removeWebSite removes the site alone, leaving its content directory where it
// is. This is what rolling back a half-created site needs: the directory may
// have been there, with content in it, long before the site was declared, and
// a create that failed is no reason to take it away.
func (client Client) removeWebSite(webSiteName string) error {
	_, err := client.Execute(fmt.Sprintf("Remove-Website -Name %s", psQuote(webSiteName)))
	return err
}

func webSitePSPath(name string) string {
	return fmt.Sprintf(`IIS:\Sites\%s`, name)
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
