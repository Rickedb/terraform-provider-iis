package agent

import (
	"encoding/json"
	"fmt"
)

type HttpRedirect struct {
	Site             string
	Path             string
	Enabled          bool   `json:"enabled"`
	Destination      string `json:"destination"`
	ExactDestination bool   `json:"exactDestination"`
	ChildOnly        bool   `json:"childOnly"`
	HttpResponseCode int    `json:"httpResponseStatus"`
}

func httpRedirectPSPath(site string, path string) string {
	return authenticationPSPath(site, path)
}

func (client Client) GetHttpRedirect(site string, path string) (*HttpRedirect, error) {
	psPath := psQuote(httpRedirectPSPath(site, path))
	command := fmt.Sprintf(`Get-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %s | ConvertTo-Json -Compress`, psPath)

	bytes, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("http redirect settings for '%s/%s' could not be found at the host", site, path)
	}

	var response HttpRedirect
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, err
	}

	response.Site = site
	response.Path = path
	return &response, nil
}

func (client Client) SetHttpRedirect(httpRedirect HttpRedirect) error {
	psPath := psQuote(httpRedirectPSPath(httpRedirect.Site, httpRedirect.Path))
	command := fmt.Sprintf(`
		Set-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %[1]s -Name enabled -Value %[2]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %[1]s -Name destination -Value %[3]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %[1]s -Name exactDestination -Value %[4]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %[1]s -Name childOnly -Value %[5]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/httpRedirect" -PSPath %[1]s -Name httpResponseStatus -Value %[6]d;
	`, psPath,
		psQuote(toPascalCase(httpRedirect.Enabled)),
		psQuote(httpRedirect.Destination),
		psQuote(toPascalCase(httpRedirect.ExactDestination)),
		psQuote(toPascalCase(httpRedirect.ChildOnly)),
		httpRedirect.HttpResponseCode)

	_, err := client.Execute(command)
	return err
}

// ResetHttpRedirect resets the HTTP redirect settings for the given location back to IIS defaults (disabled).
func (client Client) ResetHttpRedirect(site string, path string) error {
	return client.SetHttpRedirect(HttpRedirect{
		Site:             site,
		Path:             path,
		Enabled:          false,
		Destination:      "",
		ExactDestination: false,
		ChildOnly:        false,
		HttpResponseCode: 302,
	})
}
