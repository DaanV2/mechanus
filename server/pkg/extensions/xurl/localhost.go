package xurl

import "net/url"

// IsLocalHostOrigin checks if the given origin is localhost or 127.0.0.1 over http or https, on any port. The whole
// origin has to be that: a host that only starts like it, such as localhost.example.com, is another site.
func IsLocalHostOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	// An origin is a scheme, host and port, anything more makes it something else
	if origin != u.Scheme+"://"+u.Host {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	return u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
}
