package mdns

import "strings"

const localDomain = ".local"

// label is the configured host name without the .local domain, so both "mechanus" and "mechanus.local." work.
func (c ServerConfig) label() string {
	name := strings.TrimSuffix(c.HostName, ".")
	if len(name) > len(localDomain) && strings.EqualFold(name[len(name)-len(localDomain):], localDomain) {
		name = name[:len(name)-len(localDomain)]
	}

	return name
}

// Host is the name devices on the LAN can open the server with, eg: mechanus.local.
func (c ServerConfig) Host() string {
	return c.label() + localDomain
}

func (c ServerConfig) serviceType() string {
	return strings.TrimSuffix(c.ServiceType, ".") + "."
}

func (c ServerConfig) instanceName() string {
	return c.label() + "." + c.serviceType()
}
