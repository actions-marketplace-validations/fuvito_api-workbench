package executor

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Destinations limits where connections may be opened: this machine, and the hosts listed. The check is
// made where a connection is opened, so redirects, retries and every request of a run are covered. A name
// that is not allowed is refused without being looked up: a lookup alone could carry data away.
type Destinations struct{ listed []destination }

type destination struct{ host, port string } // an empty port means every port

// RefusedDestination is the error of a connection that is not allowed. No connection was opened.
type RefusedDestination struct{ Address string }

func (e *RefusedDestination) Error() string {
	return fmt.Sprintf("%s is not an allowed destination: only this machine and the hosts the person who starts the server allows (--allow-host)", e.Address)
}

// NewDestinations allows this machine and each entry, written host or host:port. There are no wildcards.
func NewDestinations(entries []string) (*Destinations, error) {
	d := &Destinations{}
	for _, entry := range entries {
		host, port, err := net.SplitHostPort(entry)
		if err == nil {
			if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
				return nil, fmt.Errorf("%q must be a host or host:port, with a port number", entry)
			}
		} else {
			host, port = strings.TrimSuffix(strings.TrimPrefix(entry, "["), "]"), ""
			if net.ParseIP(host) == nil && strings.Contains(host, ":") {
				return nil, fmt.Errorf("%q must be a host or host:port", entry)
			}
		}
		if host == "" || strings.ContainsAny(host, "*/\\ ?#@") {
			return nil, fmt.Errorf("%q must be a host or host:port, without a scheme, a path or a wildcard", entry)
		}
		d.listed = append(d.listed, destination{normalHost(host), port})
	}
	return d, nil
}

func normalHost(host string) string {
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

// DialContext opens a connection to address if it is allowed.
func (d *Destinations) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	var dialer net.Dialer
	name := normalHost(host)
	for _, l := range d.listed {
		if l.host == name && (l.port == "" || l.port == port) {
			return dialer.DialContext(ctx, network, address)
		}
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() {
			return dialer.DialContext(ctx, network, address)
		}
		return nil, &RefusedDestination{address}
	}
	if name != "localhost" {
		return nil, &RefusedDestination{address}
	}
	// connect to the address that was checked, so the name cannot change in between
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, name)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if !ip.IP.IsLoopback() {
			return nil, &RefusedDestination{address}
		}
	}
	err = &RefusedDestination{address}
	for _, ip := range ips {
		var conn net.Conn
		if conn, err = dialer.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port)); err == nil {
			return conn, nil
		}
	}
	return nil, err
}

// Client is an HTTP client held to these destinations, for requests that do not go through an Executor.
// It uses no proxy: a proxy would open the connection somewhere else.
func (d *Destinations) Client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{DialContext: d.DialContext}}
}

// dialAddress is the host:port a transport dials for u.
func dialAddress(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	return net.JoinHostPort(u.Hostname(), port)
}
