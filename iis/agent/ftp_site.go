package agent

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// IIS keeps FTP sites in the very same IIS:\Sites collection as web sites, and
// tells the two apart by the protocol of their bindings: a site bound over
// "ftp" is an FTP site. Everything an FTP site configures beyond that lives in
// its <ftpServer> element, which the WebAdministration provider exposes as
// dotted property names below the site - "ftpServer.allowUTF8" and the like -
// so the reads and writes here address the site exactly the way web_site.go
// does.

type FtpSite struct {
	Id              string
	Name            string
	State           string
	PhysicalPath    string
	Username        string
	Password        string
	ServerAutoStart bool
	AllowUtf8       bool
	Bindings        []FtpBinding
}

// FtpBinding is an FTP site's binding. Unlike an HTTP binding it carries no
// certificate of its own: FTP over SSL is configured once for the whole site.
type FtpBinding struct {
	Ip         string
	Port       int
	HostHeader string
}

// FtpProtocol is the binding protocol that marks a site as an FTP site.
const FtpProtocol = "ftp"

type ftpSiteResponse struct {
	Id              int                  `json:"id"`
	Name            string               `json:"name"`
	State           string               `json:"state"`
	PhysicalPath    string               `json:"physicalPath"`
	Username        string               `json:"userName"`
	Password        string               `json:"password"`
	ServerAutoStart bool                 `json:"serverAutoStart"`
	AllowUtf8       bool                 `json:"allowUtf8"`
	Bindings        []ftpBindingResponse `json:"bindings"`
}

type ftpBindingResponse struct {
	Protocol           string                     `json:"protocol"`
	BindingInformation bindingInformationResponse `json:"bindingInformation"`
}

// ftpSiteQuery projects the site into exactly the fields this provider manages.
//
// Piping the site straight into ConvertTo-Json the way GetWebSite does is not
// an option here: an FTP site's <ftpServer> element carries the whole
// configuration schema behind it, and serializing it deep enough to reach the
// settings below produces megabytes of reflected type metadata.
func ftpSiteQuery(name string) string {
	return fmt.Sprintf(`Import-Module WebAdministration;
		$site = Get-Item %s -ErrorAction SilentlyContinue;
		if ($null -ne $site) {
			$ftp = $site.ftpServer;
			$result = [ordered]@{
				id = [int]$site.id;
				name = [string]$site.name;
				state = [string]$site.state;
				physicalPath = [string]$site.physicalPath;
				userName = [string]$site.userName;
				password = [string]$site.password;
				serverAutoStart = [bool]$site.serverAutoStart;
				allowUtf8 = [bool]$ftp.allowUTF8;
				bindings = @($site.bindings.Collection | ForEach-Object { [ordered]@{
					protocol = [string]$_.protocol;
					bindingInformation = [string]$_.bindingInformation;
				} });
			};
			ConvertTo-Json -InputObject $result -Compress -Depth 5;
		}
	`, psQuote(ftpSitePSPath(name)))
}

func ftpSitePSPath(name string) string {
	return fmt.Sprintf(`IIS:\Sites\%s`, name)
}

func (client Client) GetFtpSite(name string) (*FtpSite, error) {
	bytes, err := client.ExecuteQuery(ftpSiteQuery(name))
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("FTP site '%s' could not be found at the host", name)
	}

	var response ftpSiteResponse
	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, fmt.Errorf("could not read the FTP site '%s': %w", name, err)
	}

	ftpSite := mapFtpSite(&response)

	// Web sites and FTP sites share IIS:\Sites, so a name that resolves to a
	// site is not yet proof that it is the kind of site being asked about.
	// Refusing here keeps an iis_ftp_site from silently adopting - and then
	// rewriting the bindings of - a web site that happens to share its name.
	if len(ftpSite.Bindings) == 0 {
		return nil, fmt.Errorf("site '%s' exists at the host but has no FTP binding, so it is not an FTP site", name)
	}

	return ftpSite, nil
}

func (client Client) CreateFtpSite(ftpSite FtpSite) (*FtpSite, error) {
	physicalPath := strings.ReplaceAll(ftpSite.PhysicalPath, "/", `\`)

	// New-WebFtpSite always creates the site on a binding, defaulting to *:21:
	// when none is given. Creating it straight on its first configured binding
	// avoids having to replace that default right afterwards; the rest of the
	// bindings are applied by the update that follows.
	command := fmt.Sprintf(`%s
		New-WebFtpSite -Name %s -PhysicalPath $path%s -Force;
	`, ensurePhysicalPathScript(physicalPath), psQuote(ftpSite.Name), newFtpSiteBindingArgs(ftpSite.Bindings))
	if _, err := client.Execute(command); err != nil {
		return nil, err
	}

	if err := client.updateFtpSite(ftpSite); err != nil {
		if deleteErr := client.DeleteFtpSite(ftpSite.Name); deleteErr != nil {
			return nil, fmt.Errorf("%w (rolling back FTP site '%s' also failed: %v)", err, ftpSite.Name, deleteErr)
		}
		return nil, err
	}

	return client.GetFtpSite(ftpSite.Name)
}

func (client Client) UpdateFtpSite(ftpSite FtpSite) error {
	existing, err := client.GetFtpSite(ftpSite.Name)
	if err != nil {
		return err
	}

	if err := client.updateFtpSite(ftpSite); err != nil {
		client.updateFtpSite(*existing)
		return err
	}

	return nil
}

func (client Client) updateFtpSite(ftpSite FtpSite) error {
	physicalPath := strings.ReplaceAll(ftpSite.PhysicalPath, "/", `\`)

	var sb strings.Builder
	sb.WriteString(`Import-Module WebAdministration;`)
	sb.WriteString(ensurePhysicalPathScript(physicalPath))

	setProp := fmt.Sprintf(`Set-ItemProperty -Path %s`, psQuote(ftpSitePSPath(ftpSite.Name)))
	set := func(name string, value string) {
		sb.WriteString(fmt.Sprintf(`%s -Name %s -Value %s;`, setProp, name, value))
	}
	setString := func(name string, value string) { set(name, psQuote(value)) }
	setBool := func(name string, value bool) { set(name, psQuote(toPascalCase(value))) }

	sb.WriteString(fmt.Sprintf(`%s -Name physicalPath -Value $path;`, setProp))
	setBool("serverAutoStart", ftpSite.ServerAutoStart)
	setString("userName", ftpSite.Username)
	setString("password", ftpSite.Password)
	setBool("ftpServer.allowUTF8", ftpSite.AllowUtf8)

	if len(ftpSite.Bindings) > 0 {
		bindings, err := psBindingCollection(asBindings(ftpSite.Bindings))
		if err != nil {
			return err
		}
		set("bindings", bindings)
	}

	_, err := client.Execute(sb.String())
	return err
}

func (client Client) DeleteFtpSite(name string) error {
	command := fmt.Sprintf("Import-Module WebAdministration;\nRemove-Website -Name %s;\n", psQuote(name))
	_, err := client.Execute(command)
	return err
}

// newFtpSiteBindingArgs renders the New-WebFtpSite arguments describing the
// site's first binding, for the same reason newWebSiteBindingArgs does: a site
// cannot exist without one, and left to itself the cmdlet picks *:21:.
func newFtpSiteBindingArgs(bindings []FtpBinding) string {
	if len(bindings) == 0 {
		return ""
	}

	binding := bindings[0]
	var sb strings.Builder
	if binding.Port > 0 {
		sb.WriteString(fmt.Sprintf(" -Port %d", binding.Port))
	}
	// The cmdlet already binds every unassigned address by default, and not
	// every version of it accepts "*" spelled out.
	if binding.Ip != "" && binding.Ip != "*" {
		sb.WriteString(fmt.Sprintf(" -IPAddress %s", psQuote(binding.Ip)))
	}
	if binding.HostHeader != "" {
		sb.WriteString(fmt.Sprintf(" -HostHeader %s", psQuote(binding.HostHeader)))
	}

	return sb.String()
}

// asBindings widens FTP bindings into the type the shared binding rendering
// works on, so that the collection is written - and its duplicates rejected -
// exactly the way a web site's is.
func asBindings(bindings []FtpBinding) []Binding {
	widened := make([]Binding, 0, len(bindings))
	for _, binding := range bindings {
		widened = append(widened, Binding{
			Protocol:   FtpProtocol,
			Ip:         binding.Ip,
			Port:       binding.Port,
			HostHeader: binding.HostHeader,
		})
	}

	return widened
}

func mapFtpSite(response *ftpSiteResponse) *FtpSite {
	bindings := []FtpBinding{}
	for _, binding := range response.Bindings {
		// A site can carry both FTP and HTTP bindings; only the FTP ones
		// belong to this resource.
		if !strings.EqualFold(binding.Protocol, FtpProtocol) {
			continue
		}

		bindings = append(bindings, FtpBinding{
			Ip:         binding.BindingInformation.Ip,
			Port:       binding.BindingInformation.Port,
			HostHeader: binding.BindingInformation.HostHeader,
		})
	}

	return &FtpSite{
		Id:              strconv.Itoa(response.Id),
		Name:            response.Name,
		State:           response.State,
		PhysicalPath:    response.PhysicalPath,
		Username:        response.Username,
		Password:        response.Password,
		ServerAutoStart: response.ServerAutoStart,
		AllowUtf8:       response.AllowUtf8,
		Bindings:        bindings,
	}
}
