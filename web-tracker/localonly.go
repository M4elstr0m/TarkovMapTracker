package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

// normalizeLocalListen accepts wildcard (0.0.0.0 / ::), loopback or private LAN
// listen addresses. It never performs DNS resolution and rejects public
// literals and hostnames. HTTP requests are still restricted to loopback/private
// clients by localOnly.
func normalizeLocalListen(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", errors.New("listen address is empty")
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", fmt.Errorf("listen address must be host:port: %w", err)
	}
	if port == "" {
		return "", errors.New("listen port is empty")
	}
	if strings.EqualFold(host, "localhost") {
		return net.JoinHostPort("127.0.0.1", port), nil
	}
	ip, ok := parseListenIP(host)
	if !ok {
		return "", fmt.Errorf("refusing non-local listen host %q: only wildcard, loopback or private LAN addresses (RFC1918, ULA, link-local) are allowed", host)
	}
	return net.JoinHostPort(ip.String(), port), nil
}

func parseListenIP(host string) (netip.Addr, bool) {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	ip = ip.Unmap()
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return ip, true
	}
	return netip.Addr{}, false
}

// parseLocalIP parses a literal loopback or private-LAN IP. Hostnames are
// rejected deliberately (no DNS resolution at validation time).
func parseLocalIP(host string) (netip.Addr, bool) {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return ip, true
	}
	return netip.Addr{}, false
}

// isLocalHost reports whether host is localhost or a literal loopback/private
// LAN IP. It deliberately does not resolve DNS names.
func isLocalHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	_, ok := parseLocalIP(host)
	return ok
}

func isLocalRemoteAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	_, ok := parseLocalIP(host)
	return ok
}

func isLocalHostHeader(hostport string) bool {
	hostport = strings.TrimSpace(hostport)
	if hostport == "" {
		return false
	}
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	} else if strings.HasPrefix(hostport, "[") && strings.HasSuffix(hostport, "]") {
		host = strings.TrimSuffix(strings.TrimPrefix(hostport, "["), "]")
	}
	return isLocalHost(host)
}

func isLocalOrigin(origin string) bool {
	u, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return isLocalHost(u.Hostname())
}

// localOnly rejects connections or HTTP requests that are not from the
// loopback or private LAN. Binding to a private/loopback address already
// prevents remote public TCP connections; these checks are defense-in-depth
// against accidental port forwarding, proxy misconfiguration and
// browser-based DNS-rebinding/CSRF attacks.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLocalRemoteAddr(r.RemoteAddr) {
			http.Error(w, "forbidden: private LAN or loopback connections only", http.StatusForbidden)
			return
		}
		if !isLocalHostHeader(r.Host) {
			http.Error(w, "forbidden: private LAN or loopback Host header required", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" && !isLocalOrigin(origin) {
			http.Error(w, "forbidden: private LAN or loopback Origin required", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
