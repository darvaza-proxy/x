// Package net provides generic network helpers and aliases of some
// useful standard types.
package net

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"

	"golang.org/x/net/idna"

	"darvaza.org/core"
)

// SplitHostPort splits a network address into host and port,
// validating the host and port in the process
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

// JoinHostPort combines a given host address and a port, validating
// the provided IP address or name in the process
func JoinHostPort(host string, port uint16) (string, error) {
	host, err := stringifyAddr(host)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s:%v", host, port), nil
}

func stringifyAddr(host string) (string, error) {
	addr, err := core.ParseAddr(host)
	if err == nil {
		// IP Address
		switch {
		case addr.IsUnspecified():
			host = ""
		case addr.Is6():
			host = fmt.Sprintf("[%s]", addr.String())
		default:
			// IPv4
			host = addr.String()
		}

		return host, nil
	}

	s, err := idna.ToASCII(host)
	if err == nil {
		// good name
		return s, nil
	}

	// invalid host
	return "", err
}

// JoinAllHostPorts combines a list of addresses and a list of ports, validating
// the provided IP addresses or name in the process
func JoinAllHostPorts(addresses []string, ports []uint16) ([]string, error) {
	var out []string

	for _, s := range addresses {
		addr, err := stringifyAddr(s)
		if err != nil {
			return out, err
		}

		for _, p := range ports {
			out = append(out, fmt.Sprintf("%s:%v", addr, p))
		}
	}

	return out, nil
}
