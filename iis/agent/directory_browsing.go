package agent

import (
	"encoding/json"
	"fmt"
)

type DirectoryBrowsing struct {
	Site    string
	Path    string
	Enabled bool `json:"enabled"`
}

func directoryBrowsingPSPath(site string, path string) string {
	return authenticationPSPath(site, path)
}

func (client Client) GetDirectoryBrowsing(site string, path string) (*DirectoryBrowsing, error) {
	psPath := psQuote(directoryBrowsingPSPath(site, path))
	command := fmt.Sprintf(`Get-WebConfigurationProperty -Filter "/system.webServer/directoryBrowse" -PSPath %s -Name "." | Select-Object -Property enabled | ConvertTo-Json -Compress`, psPath)

	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("directory browsing settings for '%s/%s' could not be found at the host", site, path)
	}

	var response DirectoryBrowsing
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, err
	}

	response.Site = site
	response.Path = path
	return &response, nil
}

func (client Client) SetDirectoryBrowsing(directoryBrowsing DirectoryBrowsing) error {
	psPath := psQuote(directoryBrowsingPSPath(directoryBrowsing.Site, directoryBrowsing.Path))
	command := fmt.Sprintf(`
		Set-WebConfigurationProperty -Filter "/system.webServer/directoryBrowse" -PSPath %s -Name enabled -Value %s;
	`, psPath, psQuote(toPascalCase(directoryBrowsing.Enabled)))

	_, err := client.Execute(command)
	return err
}

// ResetDirectoryBrowsing resets directory browsing for the given location back to the IIS default (disabled).
func (client Client) ResetDirectoryBrowsing(site string, path string) error {
	return client.SetDirectoryBrowsing(DirectoryBrowsing{
		Site:    site,
		Path:    path,
		Enabled: false,
	})
}
