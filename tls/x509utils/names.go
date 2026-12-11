package x509utils

import (
	"crypto/x509"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"

	"darvaza.org/core"
)

// Names returns a list of exact names and patterns the certificate
// supports. A nil certificate yields no names.
func Names(cert *x509.Certificate) (names, patterns []string) {
	if cert == nil {
		return nil, nil
	}

	names, patterns = splitDNSNames(cert.DNSNames)
	names = appendIPAddresses(names, cert.IPAddresses)

	// deduplicate
	names = core.SliceUnique(names)
	patterns = core.SliceUnique(patterns)

	return names, patterns
}

func splitDNSNames(dnsNames []string) (names, patterns []string) {
	for _, s := range dnsNames {
		s = strings.ToLower(s)

		if strings.HasPrefix(s, "*.") {
			// pattern
			patterns = append(patterns, s[1:])
		} else if s != "" {
			// literal
			names = append(names, s)
		}
	}

	return names, patterns
}

func appendIPAddresses(names []string, addrs []net.IP) []string {
	for _, ip := range addrs {
		// AddrFromSlice reports ok only for 4- or 16-byte slices, both of
		// which yield a valid address; Unmap drops any 4-in-6 mapping so the
		// stored key matches the form the lookup paths produce.
		if addr, ok := netip.AddrFromSlice(ip); ok {
			names = append(names, bracketAddr(addr.Unmap()))
		}
	}
	return names
}

// Hostname sanitises the host of a parsed URL, removing its port, and
// returns the name, in the ASCII form certificates carry, or the IP
// address without brackets. A nil URL is refused.
func Hostname(u *url.URL) (string, bool) {
	if u == nil {
		// no URL
		return "", false
	}
	return SanitizeName(u.Host)
}

// SanitizeName validates a host name, removing its port and brackets if
// present, and returns the name, in the ASCII form certificates carry,
// or the IP address without brackets. Certificates are looked up by the
// key NameAsKey gives.
func SanitizeName(name string) (string, bool) {
	host, addr, ok := doSanitizeName(name)
	switch {
	case !ok:
		return "", false
	case addr.IsValid():
		// an IP address, without brackets
		return addr.String(), true
	default:
		// a name
		return host, true
	}
}

// NameAsKey takes a host name and returns the key certificates are
// looked up by: the sanitised name, or the IP address in brackets, the
// form Names gives an IP address.
func NameAsKey(name string) (string, bool) {
	host, addr, ok := doSanitizeName(name)
	switch {
	case !ok:
		return "", false
	case addr.IsValid():
		// an IP address, in brackets
		return bracketAddr(addr), true
	default:
		// a name
		return host, true
	}
}

// doSanitizeName validates a host name, removing its port and brackets
// if present, and returns either the name, in the ASCII form
// certificates carry, or, when it holds an IP address, that address
// with any 4-in-6 mapping and scope zone dropped. Names stores an IP
// address in that form, so its keys meet those the lookups build.
func doSanitizeName(name string) (string, netip.Addr, bool) {
	if name == "" {
		return "", netip.Addr{}, false
	}

	addr, host, _, err := core.SplitAddrPortASCII(name)
	switch {
	case err != nil, host == "":
		// invalid, or a port alone
		return "", netip.Addr{}, false
	case addr.IsValid():
		// an IP address
		return "", addr.Unmap().WithZone(""), true
	default:
		// SplitAddrPortASCII refuses a name holding '%', so a name
		// carries no scope zone to strip.
		return host, netip.Addr{}, true
	}
}

// bracketAddr formats an IP address in brackets, the form an IP address
// takes as a certificate name key.
func bracketAddr(addr netip.Addr) string {
	return fmt.Sprintf("[%s]", addr)
}

// NameAsIP takes an IP address, removing its port and brackets if
// present, and returns it in brackets, the key certificates are looked
// up by, with any 4-in-6 mapping and scope zone dropped. A name is
// refused.
//
// Deprecated: Use NameAsKey, which gives the same key for an IP address
// and takes a name as well.
func NameAsIP(name string) (string, bool) {
	if _, addr, ok := doSanitizeName(name); ok && addr.IsValid() {
		// an IP address, in brackets
		return bracketAddr(addr), true
	}
	return "", false
}

// NameAsSuffix takes a sanitised host name and returns the key a
// certificate pattern matching it is stored under: the name from its
// first dot on, the dot included.
func NameAsSuffix(name string) (string, bool) {
	if idx := strings.IndexRune(name, '.'); idx > 0 {
		name = name[idx:]
		return name, len(name) > 1
	}
	return "", false
}
