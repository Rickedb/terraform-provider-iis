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
	Protocol           string                     `json:"protocol"`
	BindingInformation bindingInformationResponse `json:"bindingInformation"`
}

func (client Client) GetWebSite(name string) (*WebSite, error) {
	var response websiteResponse
	command := fmt.Sprintf("Get-Website -Name %s | ConvertTo-Json -Compress", psQuote(name))
	bytes, err := client.Execute(command)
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
	command := fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
            New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
        }
		New-Website -Name %s -PhysicalPath $path;
	`, psQuote(physicalPath), psQuote(webSite.Name))
	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	err = client.updateWebSite(webSite)
	if err != nil {
		return nil, client.DeleteWebSite(webSite.Name)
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
	sb.WriteString(fmt.Sprintf(`
		$siteName=%s;
		Get-WebBinding -Name $siteName | ForEach-Object { Remove-WebBinding -Name $siteName -BindingInformation $_.bindingInformation -Protocol $_.protocol; };`, siteName))

	for _, binding := range webSite.Bindings {
		str := fmt.Sprintf("New-WebBinding -Name %s -IPAddress %s -Port %d -HostHeader %s -Protocol %s%s;",
			siteName, psQuote(binding.Ip), binding.Port, psQuote(binding.HostHeader), psQuote(binding.Protocol),
			func() string {
				if binding.Protocol == "https" && binding.RequireSni {
					return " -SslFlags 1"
				}
				return ""
			}())
		sb.WriteString(str)

		if binding.Protocol == "https" && binding.CertificateThumbprint != "" {
			storeName := binding.CertificateStoreName
			if storeName == "" {
				storeName = "My"
			}
			sb.WriteString(fmt.Sprintf(`
				(Get-WebBinding -Name %s -Port %d -IPAddress %s -HostHeader %s -Protocol https).AddSslCertificate(%s, %s);`,
				siteName, binding.Port, psQuote(binding.Ip), psQuote(binding.HostHeader), psQuote(binding.CertificateThumbprint), psQuote(storeName)))
		}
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

func mapWebSite(response *websiteResponse) *WebSite {
	bindings := []Binding{}
	for _, binding := range response.Bindings.Collection {
		bindings = append(bindings, Binding{
			Protocol:   binding.Protocol,
			Ip:         binding.BindingInformation.Ip,
			Port:       binding.BindingInformation.Port,
			HostHeader: binding.BindingInformation.HostHeader,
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
