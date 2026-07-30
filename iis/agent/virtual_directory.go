package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type VirtualDirectory struct {
	Id              string
	Name            string `json:"name"`
	PhysicalPath    string `json:"PhysicalPath"`
	Username        string `json:"userName"`
	Password        string `json:"password"`
	Site            string
	ApplicationPath string
}

func (client Client) GetVirtualDirectory(site string, applicationPath string, name string) (*VirtualDirectory, error) {
	var response VirtualDirectory
	command := fmt.Sprintf("Get-WebVirtualDirectory -Site %s -Application %s -Name %s | ConvertTo-Json -Compress",
		psQuote(site), psQuote(applicationPath), psQuote(name))
	bytes, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("virtual directory '%s/%s/%s' could not be found at the host", site, applicationPath, name)
	}

	json.Unmarshal(*bytes, &response)
	response.Site = site
	response.ApplicationPath = applicationPath
	response.Name = name
	response.Id = fmt.Sprintf("%s_%s_%s", response.Site, response.ApplicationPath, response.Name)
	return &response, nil
}

func (client Client) CreateVirtualDirectory(virtualDirectory VirtualDirectory) (*VirtualDirectory, error) {
	physicalPath := strings.ReplaceAll(virtualDirectory.PhysicalPath, "/", `\`)
	command := fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
            New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
        }
		New-WebVirtualDirectory -Site %s -Application %s -Name %s -PhysicalPath $path;
	`, psQuote(physicalPath),
		psQuote(virtualDirectory.Site),
		psQuote(virtualDirectory.ApplicationPath),
		psQuote(virtualDirectory.Name))

	_, err := client.Execute(command)
	if err != nil {
		return nil, err
	}

	err = client.updateVirtualDirectory(virtualDirectory)
	if err != nil {
		return nil, client.DeleteVirtualDirectory(virtualDirectory.Site, virtualDirectory.ApplicationPath, virtualDirectory.Name)
	}

	return client.GetVirtualDirectory(virtualDirectory.Site, virtualDirectory.ApplicationPath, virtualDirectory.Name)
}

func (client Client) UpdateVirtualDirectory(virtualDirectory VirtualDirectory) error {
	existingVirtualDirectory, err := client.GetVirtualDirectory(virtualDirectory.Site, virtualDirectory.ApplicationPath, virtualDirectory.Name)
	if err != nil {
		return err
	}

	err = client.updateVirtualDirectory(virtualDirectory)
	if err != nil {
		client.updateVirtualDirectory(*existingVirtualDirectory)
		return err
	}

	return nil
}

func (client Client) DeleteVirtualDirectory(site string, applicationPath string, name string) error {
	command := fmt.Sprintf("Remove-WebVirtualDirectory -Site %s -Application %s -Name %s", psQuote(site), psQuote(applicationPath), psQuote(name))
	_, err := client.Execute(command)
	if err != nil {
		return err
	}

	return nil
}

func (client Client) updateVirtualDirectory(virtualDirectory VirtualDirectory) error {
	var sb strings.Builder
	physicalPath := strings.ReplaceAll(virtualDirectory.PhysicalPath, "/", `\`)
	sb.WriteString(`Import-Module WebAdministration;`)
	sb.WriteString(fmt.Sprintf(`
		$path=%s
		if (!(Test-Path $path)){
            New-Item -ItemType Directory -Path $path;
			icacls $path /grant "IIS_IUSRS:(OI)(CI)F" /T
        }
	`, psQuote(physicalPath)))

	applicationPath := strings.Trim(virtualDirectory.ApplicationPath, "/")
	path := psQuote(fmt.Sprintf(`IIS:\Sites\%s\%s\%s`, virtualDirectory.Site, applicationPath, virtualDirectory.Name))
	setProp := fmt.Sprintf(`Set-ItemProperty -Path %s`, path)
	sb.WriteString(fmt.Sprintf(`%s -Name physicalPath -Value $path;`, setProp))
	sb.WriteString(fmt.Sprintf(`%s -Name userName -Value %s;`, setProp, psQuote(virtualDirectory.Username)))
	sb.WriteString(fmt.Sprintf(`%s -Name password -Value %s;`, setProp, psQuote(virtualDirectory.Password)))

	command := sb.String()
	_, err := client.Execute(command)
	if err != nil {
		return err
	}

	return nil
}
