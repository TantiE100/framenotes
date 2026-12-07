package httpx

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

const ipv6PrefixBits = 64

func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return normalizeAddress(strings.TrimSpace(parts[len(parts)-1]))
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return normalizeAddress(r.RemoteAddr)
	}
	return normalizeAddress(host)
}

func normalizeAddress(text string) string {
	address, err := netip.ParseAddr(text)
	if err != nil || address.Is4() || address.Is4In6() {
		return text
	}
	prefix, err := address.Prefix(ipv6PrefixBits)
	if err != nil {
		return text
	}
	return prefix.String()
}

func IsHTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}
