package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ApplicationPool struct {
	Id                    string
	Name                  string
	StartMode             string
	PipelineMode          string
	ManagedRuntimeVersion string
	Enable32BitWin64      bool
	QueueLength           int
	CPU                   CPU
	ProcessModel          ProcessModel
	Recycling             Recycling
	RapidFailProtection   Failure
	//ProcessOrphaning      ProcessOrphaning    `json:"Failure"`
}

type ProcessModel struct {
	IdentityType      string
	Username          string
	LoadUserProfile   bool
	IdleTimeout       int
	IdleTimeoutAction string
	MaxProcesses      int
	PingingEnabled    bool
	PingInterval      int
	PingResponseTime  int
	StartupTimeLimit  int
	ShutdownTimeLimit int
}

type applicationPoolResponse struct {
	Name                  string           `json:"Name"`
	State                 AppPoolState     `json:"State"`
	AutoStart             bool             `json:"AutoStart"`
	StartMode             StartMode        `json:"StartMode"`
	PipelineMode          PipelineMode     `json:"ManagedPipelineMode"`
	ManagedRuntimeVersion string           `json:"ManagedRuntimeVersion"`
	Enable32BitWin64      bool             `json:"Enable32BitAppOnWin64"`
	QueueLength           int64            `json:"QueueLength"`
	CPU                   CPU              `json:"Cpu"`
	ProcessModel          JsonProcessModel `json:"ProcessModel"`
	Recycling             Recycling        `json:"Recycling"`
	RapidFailProtection   Failure          `json:"Failure"`
	//ProcessOrphaning      ProcessOrphaning    `json:"Failure"`
}

type AppPoolState string
type StartMode string
type PipelineMode string

type CPU struct {
	Limit int64 `json:"Limit"`
	//LimitInterval            int64  `json:"limit_interval"`
	Action                   ProcessorAction `json:"Action"`
	ProcessorAffinityEnabled bool            `json:"SmpAffinitized"`
	ProcessorAffinityMask32  int64           `json:"SmpProcessorAffinityMask"`
	ProcessorAffinityMask64  int64           `json:"SmpProcessorAffinityMask2"`
}

type JsonProcessModel struct {
	IdentityType      IdentityType      `json:"IdentityType"`
	Username          string            `json:"UserName"`
	LoadUserProfile   bool              `json:"LoadUserProfile"`
	IdleTimeout       DurationMinutes   `json:"IdleTimeout"`
	IdleTimeoutAction IdleTimeoutAction `json:"IdleTimeoutAction"`
	MaxProcesses      int64             `json:"MaxProcesses"`
	PingingEnabled    bool              `json:"PingingEnabled"`
	PingInterval      DurationSeconds   `json:"PingInterval"`
	PingResponseTime  DurationSeconds   `json:"PingResponseTime"`
	StartupTimeLimit  DurationSeconds   `json:"StartupTimeLimit"`
	ShutdownTimeLimit DurationSeconds   `json:"ShutdownTimeLimit"`
}

type IdentityType string
type IdleTimeoutAction string
type ProcessorAction string

type Failure struct {
	OrphanWorkerProcessEnabled    bool                     `json:"OrphanWorkerProcess"`
	OrphanActionExe               string                   `json:"OrphanActionExe"`
	OrphanActionParams            string                   `json:"OrphanActionParams"`
	RapidFailProtectionEnabled    bool                     `json:"RapidFailProtection"`
	LoadBalancerCapabilities      LoadBalancerCapabilities `json:"LoadBalancerCapabilities"`
	RapidFailProtectionMaxCrashes int64                    `json:"RapidFailProtectionMaxCrashes"`
	AutoShutdownExe               string                   `json:"AutoShutdownExe"`
	AutoShutdownParams            string                   `json:"AutoShutdownParams"`
	//Interval                 int64  `json:"interval"`
}

type LoadBalancerCapabilities string

type Recycling struct {
	DisableOverlappedRecycle     bool            `json:"DisallowOverlappingRotation"`
	DisableRecycleOnConfigChange bool            `json:"DisallowRotationOnConfigChange"`
	PeriodicRestart              PeriodicRestart `json:"PeriodicRestart"`
}

type LogEvents struct {
	Time           bool `json:"time"`
	Requests       bool `json:"requests"`
	Schedule       bool `json:"schedule"`
	Memory         bool `json:"memory"`
	IsapiUnhealthy bool `json:"isapi_unhealthy"`
	OnDemand       bool `json:"on_demand"`
	ConfigChange   bool `json:"config_change"`
	PrivateMemory  bool `json:"private_memory"`
}

type PeriodicRestart struct {
	//TimeInterval  int64         `json:"time_interval"`
	PrivateMemory int64 `json:"PrivateMemory"`
	RequestLimit  int64 `json:"Requests"`
	VirtualMemory int64 `json:"Memory"`
}

func (client Client) GetAppPool(name string) (*ApplicationPool, error) {
	var response applicationPoolResponse
	command := fmt.Sprintf("Get-IISAppPool -Name %s -WarningAction Stop | ConvertTo-Json -Compress", psQuote(name))
	bytes, err := client.ExecuteQuery(command)
	if err != nil {
		return nil, err
	}

	if len(*bytes) == 0 {
		return nil, fmt.Errorf("application pool '%s' could not be found at the host", name)
	}

	if err := json.Unmarshal(*bytes, &response); err != nil {
		return nil, fmt.Errorf("could not decode application pool '%s': %w", name, err)
	}

	appPool := mapToApplicationPool(&response)
	return appPool, nil
}

func (client Client) DeleteAppPool(name string) error {
	command := fmt.Sprintf("Remove-WebAppPool -Name %s", psQuote(name))
	_, err := client.Execute(command)
	if err != nil {
		return err
	}
	return nil
}

func (client Client) CreateAppPool(appPool ApplicationPool) (*ApplicationPool, error) {
	_, err := client.Execute(fmt.Sprintf(`New-WebAppPool -Name %s;`, psQuote(appPool.Name)))
	if err == nil {
		err = client.UpdateAppPool(appPool)
		if err != nil {
			client.DeleteAppPool(appPool.Name)
			return nil, err
		}
	}

	return client.GetAppPool(appPool.Name)
}

func (client Client) UpdateAppPool(appPool ApplicationPool) error {
	existingAppPool, err := client.GetAppPool(appPool.Name)
	if err != nil {
		return err
	}

	err = client.updateAppPool(appPool)
	if err != nil {
		client.updateAppPool(*existingAppPool)
		return err
	}

	return nil
}

func (client Client) updateAppPool(appPool ApplicationPool) error {
	var sb strings.Builder
	sb.WriteString(`Import-Module WebAdministration;`)
	path := psQuote(fmt.Sprintf(`IIS:\AppPools\%s`, appPool.Name))
	setProp := fmt.Sprintf(`Set-ItemProperty -Path %s`, path)
	sb.WriteString(fmt.Sprintf(`%s -Name startMode -Value %s;`, setProp, psQuote(appPool.StartMode)))
	sb.WriteString(fmt.Sprintf(`%s -Name managedPipelineMode -Value %s;`, setProp, psQuote(appPool.PipelineMode)))
	sb.WriteString(fmt.Sprintf(`%s -Name managedRuntimeVersion -Value %s;`, setProp, psQuote(appPool.ManagedRuntimeVersion)))
	sb.WriteString(fmt.Sprintf(`%s -Name enable32BitAppOnWin64 -Value %s;`, setProp, psQuote(toPascalCase(appPool.Enable32BitWin64))))
	sb.WriteString(fmt.Sprintf(`%s -Name queueLength -Value %d;`, setProp, appPool.QueueLength))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.identityType -Value %s;`, setProp, psQuote(appPool.ProcessModel.IdentityType)))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.username -Value %s;`, setProp, psQuote(appPool.ProcessModel.Username)))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.loadUserProfile -Value %s;`, setProp, psQuote(toPascalCase(appPool.ProcessModel.LoadUserProfile))))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.idleTimeout -Value %s;`, setProp, psQuote(DurationMinutes(appPool.ProcessModel.IdleTimeout).toTimeString())))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.idleTimeoutAction -Value %s;`, setProp, psQuote(appPool.ProcessModel.IdleTimeoutAction)))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.maxProcesses -Value %d;`, setProp, appPool.ProcessModel.MaxProcesses))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.pingingEnabled -Value %s;`, setProp, psQuote(toPascalCase(appPool.ProcessModel.PingingEnabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.pingInterval -Value %s;`, setProp, psQuote(DurationSeconds(appPool.ProcessModel.PingInterval).toTimeString())))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.pingResponseTime -Value %s;`, setProp, psQuote(DurationSeconds(appPool.ProcessModel.PingResponseTime).toTimeString())))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.startupTimeLimit -Value %s;`, setProp, psQuote(DurationSeconds(appPool.ProcessModel.StartupTimeLimit).toTimeString())))
	sb.WriteString(fmt.Sprintf(`%s -Name processModel.shutdownTimeLimit -Value %s;`, setProp, psQuote(DurationSeconds(appPool.ProcessModel.ShutdownTimeLimit).toTimeString())))

	sb.WriteString(fmt.Sprintf(`%s -Name recycling.disallowOverlappingRotation -Value %s;`, setProp, psQuote(toPascalCase(appPool.Recycling.DisableOverlappedRecycle))))
	sb.WriteString(fmt.Sprintf(`%s -Name recycling.disallowRotationOnConfigChange -Value %s;`, setProp, psQuote(toPascalCase(appPool.Recycling.DisableRecycleOnConfigChange))))
	sb.WriteString(fmt.Sprintf(`%s -Name recycling.periodicRestart.privateMemory -Value %d;`, setProp, appPool.Recycling.PeriodicRestart.PrivateMemory))
	sb.WriteString(fmt.Sprintf(`%s -Name recycling.periodicRestart.requests -Value %d;`, setProp, appPool.Recycling.PeriodicRestart.RequestLimit))
	sb.WriteString(fmt.Sprintf(`%s -Name recycling.periodicRestart.memory -Value %d;`, setProp, appPool.Recycling.PeriodicRestart.VirtualMemory))

	sb.WriteString(fmt.Sprintf(`%s -Name cpu.limit -Value %d;`, setProp, appPool.CPU.Limit))
	sb.WriteString(fmt.Sprintf(`%s -Name cpu.action -Value %s;`, setProp, psQuote(string(appPool.CPU.Action))))
	sb.WriteString(fmt.Sprintf(`%s -Name cpu.smpAffinitized -Value %s;`, setProp, psQuote(toPascalCase(appPool.CPU.ProcessorAffinityEnabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name cpu.smpProcessorAffinityMask -Value %d;`, setProp, appPool.CPU.ProcessorAffinityMask32))
	sb.WriteString(fmt.Sprintf(`%s -Name cpu.smpProcessorAffinityMask2 -Value %d;`, setProp, appPool.CPU.ProcessorAffinityMask64))

	sb.WriteString(fmt.Sprintf(`%s -Name failure.rapidFailProtection -Value %s;`, setProp, psQuote(toPascalCase(appPool.RapidFailProtection.RapidFailProtectionEnabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.rapidFailProtectionMaxCrashes -Value %d;`, setProp, appPool.RapidFailProtection.RapidFailProtectionMaxCrashes))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.orphanWorkerProcess -Value %s;`, setProp, psQuote(toPascalCase(appPool.RapidFailProtection.OrphanWorkerProcessEnabled))))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.orphanActionExe -Value %s;`, setProp, psQuote(appPool.RapidFailProtection.OrphanActionExe)))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.orphanActionParams -Value %s;`, setProp, psQuote(appPool.RapidFailProtection.OrphanActionParams)))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.autoShutdownExe -Value %s;`, setProp, psQuote(appPool.RapidFailProtection.AutoShutdownExe)))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.autoShutdownParams -Value %s;`, setProp, psQuote(appPool.RapidFailProtection.AutoShutdownParams)))
	sb.WriteString(fmt.Sprintf(`%s -Name failure.loadBalancerCapabilities -Value %s;`, setProp, psQuote(string(appPool.RapidFailProtection.LoadBalancerCapabilities))))

	_, err := client.Execute(sb.String())
	return err
}

func mapToApplicationPool(response *applicationPoolResponse) *ApplicationPool {
	return &ApplicationPool{
		Id:                    response.Name,
		Name:                  response.Name,
		StartMode:             string(response.StartMode),
		PipelineMode:          string(response.PipelineMode),
		ManagedRuntimeVersion: response.ManagedRuntimeVersion,
		Enable32BitWin64:      response.Enable32BitWin64,
		QueueLength:           int(response.QueueLength),
		ProcessModel: ProcessModel{
			IdentityType:      string(response.ProcessModel.IdentityType),
			Username:          response.ProcessModel.Username,
			LoadUserProfile:   response.ProcessModel.LoadUserProfile,
			IdleTimeout:       int(response.ProcessModel.IdleTimeout),
			IdleTimeoutAction: string(response.ProcessModel.IdleTimeoutAction),
			MaxProcesses:      int(response.ProcessModel.MaxProcesses),
			PingingEnabled:    response.ProcessModel.PingingEnabled,
			PingInterval:      int(response.ProcessModel.PingInterval),
			PingResponseTime:  int(response.ProcessModel.PingResponseTime),
			StartupTimeLimit:  int(response.ProcessModel.StartupTimeLimit),
			ShutdownTimeLimit: int(response.ProcessModel.ShutdownTimeLimit),
		},
		CPU:                 response.CPU,
		Recycling:           response.Recycling,
		RapidFailProtection: response.RapidFailProtection,
	}
}

func (l *LoadBalancerCapabilities) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	// Values are Microsoft.Web.Administration.LoadBalancerCapabilities, which
	// starts at 1 rather than 0.
	switch number {
	case 1:
		*l = "TcpLevel"
	case 2:
		*l = "HttpLevel"
	default:
		*l = "Unknown"
	}
	return nil
}

func (state *AppPoolState) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "Starting"
	case 1:
		*state = "Started"
	case 2:
		*state = "Stopping"
	case 3:
		*state = "Stopped"
	default:
		*state = "Unknown"
	}
	return nil
}

func (state *StartMode) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "OnDemand"
	case 1:
		*state = "AlwaysRunning"
	default:
		*state = "Unknown"
	}
	return nil
}

func (state *PipelineMode) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "Integrated"
	case 1:
		*state = "Classic"
	default:
		*state = "Unknown"
	}
	return nil
}

func (state *IdentityType) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "LocalSystem"
	case 1:
		*state = "LocalService"
	case 2:
		*state = "NetworkService"
	case 3:
		*state = "SpecificUser"
	case 4:
		*state = "ApplicationPoolIdentity"
	default:
		*state = "Unknown"
	}
	return nil
}

func (state *ProcessorAction) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "NoAction"
	case 1:
		*state = "KillW3wp"
	case 2:
		*state = "Throttle"
	case 3:
		*state = "ThrottleUnderLoad"
	default:
		*state = "Unknown"
	}
	return nil
}

func (state *IdleTimeoutAction) UnmarshalJSON(data []byte) error {
	var number int
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}

	switch number {
	case 0:
		*state = "Terminate"
	case 1:
		*state = "Suspend"
	default:
		*state = "Unknown"
	}
	return nil
}
