package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type CustomHeader struct {
	Id    string
	Site  string
	Path  string
	Name  string `json:"name"`
	Value string `json:"value"`
}

func customHeaderPSPath(site string, path string) string {
	return authenticationPSPath(site, path)
}

func (client Client) GetCustomHeader(site string, path string, name string) (*CustomHeader, error) {
	psPath := psQuote(customHeaderPSPath(site, path))
	// -Name is mandatory; "." selects the matched <add> element itself, and
	// Select-Object narrows it to the two attributes CustomHeader expects
	// rather than the whole ConfigurationElement.
	command := fmt.Sprintf(`
		Get-WebConfigurationProperty -Filter "/system.webServer/httpProtocol/customHeaders/add[@name='%s']" -PSPath %s -Name "." | Select-Object -Property name, value | ConvertTo-Json -Compress
	`, xpathEscape(name), psPath)

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 || string(*bytes) == "null" {
		return nil, fmt.Errorf("custom header '%s' for '%s/%s' could not be found at the host", name, site, path)
	}

	var response CustomHeader
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, err
	}

	response.Site = site
	response.Path = path
	response.Id = fmt.Sprintf("%s_%s_%s", site, path, name)
	return &response, nil
}

func (client Client) CreateCustomHeader(customHeader CustomHeader) (*CustomHeader, error) {
	psPath := psQuote(customHeaderPSPath(customHeader.Site, customHeader.Path))
	command := fmt.Sprintf(`
		Add-WebConfigurationProperty -Filter "/system.webServer/httpProtocol/customHeaders" -PSPath %s -Name "." -Value @{name=%s;value=%s};
	`, psPath, psQuote(customHeader.Name), psQuote(customHeader.Value))

	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	return client.GetCustomHeader(customHeader.Site, customHeader.Path, customHeader.Name)
}

func (client Client) UpdateCustomHeader(customHeader CustomHeader) error {
	psPath := psQuote(customHeaderPSPath(customHeader.Site, customHeader.Path))
	command := fmt.Sprintf(`
		Set-WebConfigurationProperty -Filter "/system.webServer/httpProtocol/customHeaders/add[@name='%s']" -PSPath %s -Name "value" -Value %s;
	`, xpathEscape(customHeader.Name), psPath, psQuote(customHeader.Value))

	_, err := client.Execute(command)
	return err
}

func (client Client) DeleteCustomHeader(site string, path string, name string) error {
	psPath := psQuote(customHeaderPSPath(site, path))
	command := fmt.Sprintf(`
		Remove-WebConfigurationProperty -Filter "/system.webServer/httpProtocol/customHeaders" -PSPath %s -Name "." -AtElement @{name='%s'};
	`, psPath, xpathEscape(name))

	_, err := client.Execute(command)
	return err
}

// xpathEscape escapes single quotes for embedding a value inside a single-quoted
// XPath predicate within a PowerShell -Filter string.
func xpathEscape(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
