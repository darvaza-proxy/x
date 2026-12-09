// Package net provides generic network helpers and aliases of some
// useful standard types.
package net

import (
	"net"
	"net/netip"
	"strconv"

	"darvaza.org/core"
)

// SplitHostPort splits a network address into host and port,
// validating the host and port in the process. It returns a missing port
// as 0, the same as port 0.
//
// Deprecated: Use core.SplitHostPort, which returns a valid port as a
// string, empty when it is missing. Any other port it returns is in
// canonical decimal form, up to 65535, so strconv.ParseUint(port, 10, 16)
// turns it into a uint16 without an error.
func SplitHostPort(hostport string) (string, uint16, error) {
	host, port, err := core.SplitHostPort(hostport)
	switch {
	case err != nil:
		return "", 0, err
	case port == "":
		return host, 0, nil
	default:
		// core.SplitHostPort returns a port of decimal digits up to 65535
		u := core.Must(strconv.ParseUint(port, 10, 16))
		return host, uint16(u), nil
	}
}

// CleanDialAddress checks a host:port address to dial through
// core.SplitAddrPortASCII, and returns it normalised: a name in its
// ASCII form, mapped through UTS 46 with any label outside ASCII in
// punycode, an IP address in its canonical text, an IPv4-mapped IPv6
// address without a zone as the IPv4 address it wraps, and the port in
// decimal without padding. An empty host, which dials the local system,
// is kept, and an unspecified address keeps its family. It refuses an
// address the split refuses, one with no port, and port 0.
func CleanDialAddress(hostport string) (string, error) {
	addr, host, port, err := core.SplitAddrPortASCII(hostport)
	switch {
	case err != nil:
		// bad host or port
		return "", err
	case port == "":
		// missing port
		return "", addrErr(hostport, "missing port")
	case port == "0":
		// port 0, which the split returns without its padding
		return "", addrErr(hostport, "invalid port")
	case addr.IsValid():
		// IP address
		return net.JoinHostPort(unmapAddr(addr).String(), port), nil
	default:
		// name, or empty host
		return net.JoinHostPort(host, port), nil
	}
}

// unmapAddr returns an IPv4-mapped IPv6 address without a zone as the
// IPv4 address it wraps, and any other address as it is, its zone kept.
func unmapAddr(addr netip.Addr) netip.Addr {
	if addr.Zone() == "" {
		// Unmap leaves an address alone unless IPv4-mapped
		return addr.Unmap()
	}
	// zone kept
	return addr
}

// addrErr returns a *net.AddrError naming the address refused and why.
func addrErr(addr, why string) error {
	return &net.AddrError{Err: why, Addr: addr}
}

// JoinHostPort checks a host through core.SplitAddrPortASCII and joins
// it with a port. A name joins in its ASCII form, mapped through UTS 46
// with any label outside ASCII in punycode, and an IP address in its
// canonical text, an IPv4-mapped IPv6 address without a zone as the IPv4
// address it wraps. An empty host is kept, an unspecified address keeps
// its family, and a host the split refuses, or one carrying a port of
// its own, is refused.
func JoinHostPort(host string, port uint16) (string, error) {
	host, err := stringifyAddr(host)
	if err != nil {
		return "", err
	}

	return doJoinHostPort(host, port), nil
}

// doJoinHostPort joins a host stringifyAddr returned and a port.
func doJoinHostPort(host string, port uint16) string {
	return net.JoinHostPort(host, strconv.FormatUint(uint64(port), 10))
}

// stringifyAddr checks a host to join with a port through
// core.SplitAddrPortASCII, and returns it without brackets: a name in
// its ASCII form, and an IP address in its canonical text, unmapped by
// unmapAddr. An empty host is kept, and a host carrying a port is
// refused.
func stringifyAddr(host string) (string, error) {
	if host == "" {
		// empty host, kept
		return "", nil
	}

	addr, s, port, err := core.SplitAddrPortASCII(host)
	switch {
	case err != nil:
		// bad host
		return "", err
	case port != "":
		// a port where the host goes
		return "", addrErr(host, "unexpected port")
	case addr.IsValid():
		// IP address
		return unmapAddr(addr).String(), nil
	default:
		// name
		return s, nil
	}
}

// JoinAllHostPorts checks and normalises every host, and joins each with
// every port, host by host. It stops at the first host refused, and
// returns the addresses joined before it with the error.
func JoinAllHostPorts(addresses []string, ports []uint16) ([]string, error) {
	var out []string

	for _, s := range addresses {
		addr, err := stringifyAddr(s)
		if err != nil {
			return out, err
		}

		for _, p := range ports {
			out = append(out, doJoinHostPort(addr, p))
		}
	}

	return out, nil
}
