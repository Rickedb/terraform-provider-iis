package agent

import (
	"encoding/json"
	"fmt"
)

type Authentication struct {
	Site      string
	Path      string
	Anonymous AnonymousAuthentication
	Windows   WindowsAuthentication
	Basic     BasicAuthentication
}

type AnonymousAuthentication struct {
	Enabled  bool   `json:"enabled"`
	Username string `json:"userName"`
	Password string `json:"password"`
}

type WindowsAuthentication struct {
	Enabled bool `json:"enabled"`
}

type BasicAuthentication struct {
	Enabled            bool   `json:"enabled"`
	DefaultLogonDomain string `json:"defaultLogonDomain"`
	Realm              string `json:"realm"`
}

func authenticationPSPath(site string, path string) string {
	trimmedPath := trimSlashes(path)
	if trimmedPath == "" {
		return fmt.Sprintf(`IIS:\Sites\%s`, site)
	}
	return fmt.Sprintf(`IIS:\Sites\%s\%s`, site, trimmedPath)
}

func trimSlashes(path string) string {
	start := 0
	end := len(path)
	for start < end && path[start] == '/' {
		start++
	}
	for end > start && path[end-1] == '/' {
		end--
	}
	return path[start:end]
}

func (client Client) GetAuthentication(site string, path string) (*Authentication, error) {
	psPath := psQuote(authenticationPSPath(site, path))
	command := fmt.Sprintf(`
		$anonymous = Get-WebConfigurationProperty -Filter "/system.webServer/security/authentication/anonymousAuthentication" -PSPath %[1]s -Name ".";
		$windows = Get-WebConfigurationProperty -Filter "/system.webServer/security/authentication/windowsAuthentication" -PSPath %[1]s -Name ".";
		$basic = Get-WebConfigurationProperty -Filter "/system.webServer/security/authentication/basicAuthentication" -PSPath %[1]s -Name ".";
		[PSCustomObject]@{
			anonymous = [PSCustomObject]@{ enabled = $anonymous.enabled; userName = $anonymous.userName; password = $anonymous.password };
			windows = [PSCustomObject]@{ enabled = $windows.enabled };
			basic = [PSCustomObject]@{ enabled = $basic.enabled; defaultLogonDomain = $basic.defaultLogonDomain; realm = $basic.realm };
		} | ConvertTo-Json -Compress;
	`, psPath)

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("authentication settings for '%s/%s' could not be found at the host", site, path)
	}

	var response struct {
		Anonymous AnonymousAuthentication `json:"anonymous"`
		Windows   WindowsAuthentication   `json:"windows"`
		Basic     BasicAuthentication     `json:"basic"`
	}
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, err
	}

	return &Authentication{
		Site:      site,
		Path:      path,
		Anonymous: response.Anonymous,
		Windows:   response.Windows,
		Basic:     response.Basic,
	}, nil
}

func (client Client) SetAuthentication(authentication Authentication) error {
	psPath := psQuote(authenticationPSPath(authentication.Site, authentication.Path))
	command := fmt.Sprintf(`
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/anonymousAuthentication" -PSPath %[1]s -Name enabled -Value %[2]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/anonymousAuthentication" -PSPath %[1]s -Name userName -Value %[3]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/anonymousAuthentication" -PSPath %[1]s -Name password -Value %[4]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/windowsAuthentication" -PSPath %[1]s -Name enabled -Value %[5]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/basicAuthentication" -PSPath %[1]s -Name enabled -Value %[6]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/basicAuthentication" -PSPath %[1]s -Name defaultLogonDomain -Value %[7]s;
		Set-WebConfigurationProperty -Filter "/system.webServer/security/authentication/basicAuthentication" -PSPath %[1]s -Name realm -Value %[8]s;
	`, psPath,
		psQuote(toPascalCase(authentication.Anonymous.Enabled)),
		psQuote(authentication.Anonymous.Username),
		psQuote(authentication.Anonymous.Password),
		psQuote(toPascalCase(authentication.Windows.Enabled)),
		psQuote(toPascalCase(authentication.Basic.Enabled)),
		psQuote(authentication.Basic.DefaultLogonDomain),
		psQuote(authentication.Basic.Realm))

	_, err := client.Execute(command)
	return err
}

// ResetAuthentication resets authentication settings for the given location back to IIS defaults:
// anonymous authentication enabled, windows and basic authentication disabled.
func (client Client) ResetAuthentication(site string, path string) error {
	return client.SetAuthentication(Authentication{
		Site: site,
		Path: path,
		Anonymous: AnonymousAuthentication{
			Enabled: true,
		},
		Windows: WindowsAuthentication{
			Enabled: false,
		},
		Basic: BasicAuthentication{
			Enabled: false,
		},
	})
}
