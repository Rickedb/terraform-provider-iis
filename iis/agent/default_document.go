package agent

import (
	"encoding/json"
	"fmt"
)

type DefaultDocument struct {
	Id    string
	Site  string
	Path  string
	Value string `json:"value"`
}

func defaultDocumentPSPath(site string, path string) string {
	return authenticationPSPath(site, path)
}

func (client Client) GetDefaultDocument(site string, path string, value string) (*DefaultDocument, error) {
	psPath := psQuote(defaultDocumentPSPath(site, path))
	command := fmt.Sprintf(`
		Get-WebConfigurationProperty -Filter "/system.webServer/defaultDocument/files/add[@value='%s']" -PSPath %s | ConvertTo-Json -Compress
	`, xpathEscape(value), psPath)

	bytes, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 || string(*bytes) == "null" {
		return nil, fmt.Errorf("default document '%s' for '%s/%s' could not be found at the host", value, site, path)
	}

	var response DefaultDocument
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, err
	}

	response.Site = site
	response.Path = path
	response.Id = fmt.Sprintf("%s_%s_%s", site, path, value)
	return &response, nil
}

func (client Client) CreateDefaultDocument(defaultDocument DefaultDocument) (*DefaultDocument, error) {
	psPath := psQuote(defaultDocumentPSPath(defaultDocument.Site, defaultDocument.Path))
	command := fmt.Sprintf(`
		Add-WebConfigurationProperty -Filter "/system.webServer/defaultDocument/files" -PSPath %s -Name "." -Value @{value=%s};
	`, psPath, psQuote(defaultDocument.Value))

	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	return client.GetDefaultDocument(defaultDocument.Site, defaultDocument.Path, defaultDocument.Value)
}

func (client Client) DeleteDefaultDocument(site string, path string, value string) error {
	psPath := psQuote(defaultDocumentPSPath(site, path))
	command := fmt.Sprintf(`
		Remove-WebConfigurationProperty -Filter "/system.webServer/defaultDocument/files" -PSPath %s -Name "." -AtElement @{value='%s'};
	`, psPath, xpathEscape(value))

	_, err := client.Execute(command)
	return err
}
