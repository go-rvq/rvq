package gitedit

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"
)

// ErrPrivateAddress is a download refused: the address is of the server's
// own network — itself, a private network, a link-local address — that a URL
// given by a user must not reach through the server.
var ErrPrivateAddress = errors.New("the address is not public")

// SafeHTTPClient is the client that downloads the URLs a user imports: it
// connects only to public addresses — checked on the address it connects to,
// after any redirect and DNS answer —, gives up after a minute, and follows
// at most 5 redirects.
func SafeHTTPClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: 15 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip == nil || !PublicIP(ip) {
				return fmt.Errorf("%s: %w", host, ErrPrivateAddress)
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: time.Minute,
		Transport: &http.Transport{
			Proxy: nil,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, addr)
			},
			TLSHandshakeTimeout: 15 * time.Second,
		},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
}

// PublicIP says whether ip is an address of the internet: not the server
// itself (loopback, unspecified), a private network, link-local, multicast,
// the shared address space of carriers (100.64.0.0/10), nor another range of
// special use (0.0.0.0/8, 192.0.0.0/24, the ones of documentation, of
// benchmarks — 198.18.0.0/15 —, 240.0.0.0/4); an IPv6 address that carries
// an IPv4 one (NAT64 64:ff9b::/96 and 64:ff9b:1::/48, 6to4 2002::/16, the
// compatible ::/96) as the one it carries; Teredo (2001::/32), its address
// hidden, never.
func PublicIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		for _, n := range specialV4 {
			if n.Contains(v4) {
				return false
			}
		}
		return true
	}
	ip = ip.To16()
	for _, n := range specialV6 {
		if n.Contains(ip) {
			return false
		}
	}
	// the IPv4 one it carries, as itself
	switch {
	case nat64.Contains(ip), compatV6.Contains(ip):
		return PublicIP(net.IP(ip[12:16]).To4())
	case nat64Local.Contains(ip):
		return false
	case sixToFour.Contains(ip):
		return PublicIP(net.IP(ip[2:6]).To4())
	}
	return true
}

func cidrs(ss ...string) []*net.IPNet {
	out := make([]*net.IPNet, len(ss))
	for i, s := range ss {
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			panic(err)
		}
		out[i] = n
	}
	return out
}

var (
	// specialV4 are the ranges of IPv4 of special use, not of the internet
	specialV4 = cidrs("0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4")
	// specialV6: Teredo (its IPv4 hidden), of documentation, the discard
	specialV6 = cidrs("2001::/32", "2001:db8::/32", "100::/64")
	nat64     = cidrs("64:ff9b::/96")[0]
	// nat64Local is the NAT64 of a site's own (RFC 8215): never the internet
	nat64Local = cidrs("64:ff9b:1::/48")[0]
	sixToFour  = cidrs("2002::/16")[0]
	compatV6   = cidrs("::/96")[0]
)
