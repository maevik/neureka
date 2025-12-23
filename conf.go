package neureka

import (
	"strconv"
)

// EurekaClientConfig contains the Eureka client configuration options.
type EurekaClientConfig struct {
	EurekaName               string   // Globally unique name used to distinguish Eureka servers.
	EurekaServerAddress      string   // Eureka server API address.
	Authorization            string   // HTTP authentication information.
	Apps                     []string // List of required service names.
	AppName                  string   // Name of this service.
	InstanceDomain           string   // Domain name of this service, or leave empty.
	InstanceIp               string   // IP address of this service, or leave empty.
	InstancePort             int      // Open port of this service.
	InstanceHomePageUrl      string   // Home page URL of this service.
	InstanceStatusUrl        string   // Status check URL of this service.
	InstanceHealthCheckUrl   string   // Health check URL of this service.
	RenewalIntervalInSecs    int64    // Heartbeat interval for this service, in seconds.
	DurationInSecs           int64    // Time in seconds to retain the registration after a missed heartbeat before deleting it.
	AppRefreshSecs           int64    // Refresh interval for service information in the required application list, in seconds.
	DropOldInstanceWhenStart bool     // Whether to delete this application's old registration before registering at startup.
}

// Id generates the instance ID.
func (e *EurekaClientConfig) Id() string {
	return e.InstanceIp + ":" + e.AppName + ":" + strconv.Itoa(e.InstancePort)
}

// HostName gets the hostname.
func (e *EurekaClientConfig) HostName() string {
	if len(e.InstanceDomain) == 0 {
		e.InstanceDomain = e.InstanceIp
	}
	return e.InstanceDomain
}

// RefreshLocalIp refreshes the local IP information.
func (e *EurekaClientConfig) RefreshLocalIp() {
	oip := e.InstanceIp
	e.InstanceIp = GetInnerIp()
	if len(e.InstanceDomain) == 0 || e.InstanceDomain == oip {
		e.InstanceDomain = e.InstanceIp
	}
}

// NewEurekaConf creates a Eureka client configuration.
func NewEurekaConf(name string) EurekaClientConfig {
	return EurekaClientConfig{
		EurekaName:             name,
		RenewalIntervalInSecs:  20,
		DurationInSecs:         40,
		AppRefreshSecs:         30,
		InstanceHealthCheckUrl: "/health",
		InstanceIp:             GetInnerIp(),
	}
}
