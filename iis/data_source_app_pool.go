package iis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rickedb/terraform-provider-iis/iis/agent"
)

func dataSourceApplicationPool() *schema.Resource {
	return &schema.Resource{
		Description: "Reads an application pool that already exists on the host",
		ReadContext: dataSourceApplicationPoolRead,
		Schema: map[string]*schema.Schema{
			applicationPoolSchema.Name: {
				Description: "The application pool name is the unique identifier for the application pool",
				Type:        schema.TypeString,
				Required:    true,
			},
			applicationPoolSchema.State: {
				Description: "The current state of the application pool",
				Type:        schema.TypeString,
				Computed:    true,
			},
			applicationPoolSchema.StartMode: {
				Description: "Configures application pool to run in On Demand Mode or Always Running Mode",
				Type:        schema.TypeString,
				Computed:    true,
			},
			applicationPoolSchema.PipelineMode: {
				Description: "Configures ASP.NET to run in Classic Mode as an ISAPI extension or in Integrated Mode where manage code is integrated into the request processing pipeline",
				Type:        schema.TypeString,
				Computed:    true,
			},
			applicationPoolSchema.RuntimeVersion: {
				Description: "Configures the application pool to load a specific .NET CLR version. The CLR version chosen should correspond to the appropriate version of the .NET Framework being used by your application",
				Type:        schema.TypeString,
				Computed:    true,
			},
			applicationPoolSchema.Enable32Bit: {
				Description: "If set to true for an application pool on a 64-bit operating system, the worker process(es) serving will be in WOW64 (Windows on Windows64) mode. Processes in WOW64 mode are 32-bit processes that load only 32-bit applications",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			applicationPoolSchema.QueueLength: {
				Description: "Maximum number of requests that HTTP.sys will queue for the application pool. When the queue is full, new requests receive a 503 (Service Unavailable) response",
				Type:        schema.TypeInt,
				Computed:    true,
			},
			applicationPoolSchema.ProcessModelSchema.Key: {
				Description: "Defines the process model settings for the application pool",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						applicationPoolSchema.ProcessModelSchema.IdentityType: {
							Description: "Configures the application pool to run as a built-in account",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.Username: {
							Description: "Configures the username for the specified identity",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.Password: {
							Description: "Configures the password for the specified identity",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.LoadUserProfile: {
							Description: "Specifies whether IIS loads the user profile for an application pool identity",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.IdleTimeout: {
							Description: "Amount of trime (in minutes) a worker process will remain idle befor it shuts down. A worker process is idle if it is not processing requests and no new requests are received",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.IdleTimeoutAction: {
							Description: "What action to perform when the Idle Time-out duration has been reached",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.MaxProcesses: {
							Description: "Maximum number of worker processes permitted to service requests for the application pool. If this number is greater than 1, the application pool is a Web Garden. On a NUMA aware system, if this number is 0, IIS will start as many worker processes as tehre are NUMA nodes for optimal performance",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.PingingEnabled: {
							Description: "If true, the worker process(es) serving the application pool are pinged periodically to ensure that they are still responsive. This process is called health monitoring",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.PingingInterval: {
							Description: "Period of time (in seconds) between health monitoring pings sent to the worker process(es) serving the application",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.PingingResponseTime: {
							Description: "Maximum time (in seconds) that a worker process is given to respond to a health monitoring ping. If the worker process does not respond, it is terminated",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.StartupTimeLimit: {
							Description: "Period of time (in seconds) a worker process is given to start up and initialize. If the worker process initialization exceeds the startup time limit, it is terminated",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.ProcessModelSchema.ShutdownTimeLimit: {
							Description: "Period of time (in seconds) a worker process is given to finish processing requests and shut down. If the worker process initialization exceeds the shutdown time limit, it is terminated",
							Type:        schema.TypeInt,
							Computed:    true,
						},
					},
				},
			},
			applicationPoolSchema.RecyclingSchema.Key: {
				Description: "Defines the conditions under which the application pool will restart automatically",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						applicationPoolSchema.RecyclingSchema.DisableOverlappedRecycle: {
							Description: "When true, IIS will not start a new worker process to replace the existing worker process during a recycle",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.RecyclingSchema.DisableRecycleOnConfigChange: {
							Description: "When true, the application pool will not recycle when its configuration has changed",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.RecyclingSchema.PeriodicRestartSchema.Key: {
							Description: "Defines the conditions under which the application pool will periodically restart",
							Type:        schema.TypeList,
							Computed:    true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									applicationPoolSchema.RecyclingSchema.PeriodicRestartSchema.PrivateMemory: {
										Description: "Amount of private memory (in KB) that a worker process can use before the application pool it belongs to is recycled",
										Type:        schema.TypeInt,
										Computed:    true,
									},
									applicationPoolSchema.RecyclingSchema.PeriodicRestartSchema.RequestLimit: {
										Description: "Number of requests that a worker process can handle before the application pool it belongs to is recycled",
										Type:        schema.TypeInt,
										Computed:    true,
									},
									applicationPoolSchema.RecyclingSchema.PeriodicRestartSchema.VirtualMemory: {
										Description: "Amount of virtual memory (in KB) that a worker process can use before the application pool it belongs to is recycled",
										Type:        schema.TypeInt,
										Computed:    true,
									},
								},
							},
						},
					},
				},
			},
			applicationPoolSchema.CPUSchema.Key: {
				Description: "Defines the CPU limit and processor affinity settings for the application pool",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						applicationPoolSchema.CPUSchema.Limit: {
							Description: "Configures the maximum percentage of CPU time (in 1/1000ths of one percent) that the worker process(es) serving the application pool are allowed to consume over a period of time",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.CPUSchema.Action: {
							Description: "Configures the action that IIS takes when a worker process serving the application pool exceeds its configured CPU limit",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.CPUSchema.ProcessorAffinityEnabled: {
							Description: "Whether the worker process(es) serving the application pool are bound to specific CPUs using processor affinity",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.CPUSchema.ProcessorAffinityMask32: {
							Description: "The hexadecimal processor affinity mask for 32-bit processes when processor affinity is enabled",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.CPUSchema.ProcessorAffinityMask64: {
							Description: "The hexadecimal processor affinity mask for 64-bit processes when processor affinity is enabled",
							Type:        schema.TypeInt,
							Computed:    true,
						},
					},
				},
			},
			applicationPoolSchema.FailureSchema.Key: {
				Description: "Defines the rapid-fail protection and orphaning behavior for the application pool",
				Type:        schema.TypeList,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						applicationPoolSchema.FailureSchema.RapidFailProtectionEnabled: {
							Description: "Whether the application pool is shut down if there are a specified number of worker process crashes within a specified period of time",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.RapidFailProtectionMaxCrashes: {
							Description: "Maximum number of worker process failures that can happen in the configured time period before the application pool is shut down by rapid-fail protection",
							Type:        schema.TypeInt,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.OrphanWorkerProcessEnabled: {
							Description: "Whether a worker process is orphaned, instead of terminated, when it is unhealthy",
							Type:        schema.TypeBool,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.OrphanActionExe: {
							Description: "The executable to run when a worker process is orphaned",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.OrphanActionParams: {
							Description: "The command-line parameters for the executable that runs when a worker process is orphaned",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.AutoShutdownExe: {
							Description: "The executable to run when the application pool is shut down due to rapid-fail protection",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.AutoShutdownParams: {
							Description: "The command-line parameters for the executable that runs when the application pool is shut down due to rapid-fail protection",
							Type:        schema.TypeString,
							Computed:    true,
						},
						applicationPoolSchema.FailureSchema.LoadBalancerCapabilities: {
							Description: "Configures the behavior of a rapid-fail protected application pool for a hardware load balancer",
							Type:        schema.TypeString,
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func dataSourceApplicationPoolRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*agent.Client)
	name := d.Get(applicationPoolSchema.Name).(string)
	appPool, err := client.GetAppPool(name)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = mapAppPoolToResourceData(*appPool, d); err != nil {
		d.SetId("")
		return diag.FromErr(err)
	}

	return nil
}
