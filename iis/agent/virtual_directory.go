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

// applicationPathArgument renders an application path for the -Application
// parameter of the *-WebVirtualDirectory cmdlets.
//
// The site root application has to be passed as an empty string, not as "/".
// New-WebVirtualDirectory concatenates -Application and -Name to build the
// virtual directory's path, so "/" produces a virtual directory registered at
// "//name" instead of "/name". IIS accepts it, but no Get-WebVirtualDirectory
// call can ever find it again by name, which turned every root virtual
// directory into a resource that was created and then reported as missing.
//
// Leading and trailing slashes are stripped for child applications too:
// "myapp" and "/myapp" are equivalent to the cmdlets, and normalizing here
// keeps the same value usable as an IIS:\ path segment.
func applicationPathArgument(applicationPath string) string {
	return strings.Trim(applicationPath, "/")
}

// virtualDirectoryItemPath builds the IIS:\ provider path for a virtual
// directory. The application path is a whole path segment, so it has to be
// dropped for the site root rather than left empty - "IIS:\Sites\site\\name"
// does not resolve.
func virtualDirectoryItemPath(site string, applicationPath string, name string) string {
	segments := []string{`IIS:\Sites`, site}
	if applicationPath := applicationPathArgument(applicationPath); applicationPath != "" {
		segments = append(segments, applicationPath)
	}

	return strings.Join(append(segments, name), `\`)
}

func (client Client) GetVirtualDirectory(site string, applicationPath string, name string) (*VirtualDirectory, error) {
	var response VirtualDirectory
	command := fmt.Sprintf("Get-WebVirtualDirectory -Site %s -Application %s -Name %s | ConvertTo-Json -Compress",
		psQuote(site), psQuote(applicationPathArgument(applicationPath)), psQuote(name))
	bytes, err := client.ExecuteQuery(command)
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
		psQuote(applicationPathArgument(virtualDirectory.ApplicationPath)),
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
	// Not Remove-WebVirtualDirectory: it asks for confirmation through
	// ShouldContinue and, unlike the other Remove-Web* cmdlets, exposes no
	// -Force to answer it (and -Confirm:$false only suppresses ShouldProcess).
	// In the non-interactive remote shell the prompt cannot be answered at all,
	// so the cmdlet always fails with "Read and Prompt functionality is not
	// available". Remove-Item on the IIS:\ path deletes the same entry.
	command := fmt.Sprintf(`Import-Module WebAdministration; Remove-Item -Path %s -Recurse -Force;`,
		psQuote(virtualDirectoryItemPath(site, applicationPath, name)))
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

	path := psQuote(virtualDirectoryItemPath(virtualDirectory.Site, virtualDirectory.ApplicationPath, virtualDirectory.Name))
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
