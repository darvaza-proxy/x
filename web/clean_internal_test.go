package web

import (
	"fmt"
	"net"
	"testing"

	"darvaza.org/core"
)

var (
	_ core.TestCase = addrErrTestCase{}
	_ core.TestCase = checkCleanHostTestCase{}
)

type addrErrTestCase struct {
	err        error
	name       string
	addr       string
	wantAddr   string
	wantReason string
}

func (tc addrErrTestCase) Name() string {
	return tc.name
}

func (tc addrErrTestCase) Test(t *testing.T) {
	got := addrErr(tc.addr, tc.err)
	if core.IsNil(tc.err) {
		core.AssertNil(t, got, "addrErr")
		return
	}

	core.AssertMustNotNil(t, got, "addrErr")
	core.AssertEqual(t, tc.wantAddr, got.Addr, "Addr")
	core.AssertEqual(t, tc.wantReason, got.Err, "Err")

	if ae, ok := tc.err.(*net.AddrError); ok {
		core.AssertSame(t, ae, got, "passed through")
	}
}

func newAddrErrTestCase(name, addr string, err error,
	wantAddr, wantReason string) addrErrTestCase {
	if core.IsNil(err) {
		panic("newAddrErrTestCase: nil err")
	}
	return addrErrTestCase{
		name:       name,
		addr:       addr,
		err:        err,
		wantAddr:   wantAddr,
		wantReason: wantReason,
	}
}

func newAddrErrNilTestCase(name, addr string, err error) addrErrTestCase {
	if !core.IsNil(err) {
		panic("newAddrErrNilTestCase: non-nil err")
	}
	return addrErrTestCase{
		name:       name,
		addr:       addr,
		err:        err,
		wantAddr:   "",
		wantReason: "",
	}
}

func addrErrTestCases() []addrErrTestCase {
	refused := &net.AddrError{Err: "invalid port", Addr: "example.com:99999"}

	return []addrErrTestCase{
		newAddrErrTestCase("reason named by addr",
			"https://:443/x", errMissingHost,
			"https://:443/x", "missing host"),
		newAddrErrTestCase("AddrError passed through",
			"https://example.com:99999/x", refused,
			"example.com:99999", "invalid port"),
		newAddrErrNilTestCase("nil", "https://:443/x", nil),
		newAddrErrNilTestCase("typed nil AddrError",
			"https://:443/x", (*net.AddrError)(nil)),
		newAddrErrTestCase("wrapped AddrError named by addr",
			"https://example.com:99999/x",
			fmt.Errorf("split: %w", refused),
			"https://example.com:99999/x",
			"split: address example.com:99999: invalid port"),
	}
}

func TestAddrErr(t *testing.T) {
	core.RunTestCases(t, addrErrTestCases())
}

type checkCleanHostTestCase struct {
	wantErr  error
	name     string
	hostPort string
	wantHost string
	wantPort string
}

func (tc checkCleanHostTestCase) Name() string {
	return tc.name
}

func (tc checkCleanHostTestCase) Test(t *testing.T) {
	host, port, err := checkCleanHost(tc.hostPort)
	if tc.wantErr != nil {
		core.AssertErrorIs(t, err, tc.wantErr, "error")
	} else {
		core.AssertNoError(t, err, "error")
	}
	core.AssertEqual(t, tc.wantHost, host, "host")
	core.AssertEqual(t, tc.wantPort, port, "port")
}

func newCheckCleanHostTestCase(name, hostPort,
	wantHost, wantPort string) checkCleanHostTestCase {
	return checkCleanHostTestCase{
		name:     name,
		hostPort: hostPort,
		wantHost: wantHost,
		wantPort: wantPort,
		wantErr:  nil,
	}
}

func newCheckCleanHostErrTestCase(name, hostPort string,
	wantErr error) checkCleanHostTestCase {
	if wantErr == nil {
		panic("newCheckCleanHostErrTestCase: nil wantErr")
	}
	return checkCleanHostTestCase{
		name:     name,
		hostPort: hostPort,
		wantHost: "",
		wantPort: "",
		wantErr:  wantErr,
	}
}

func checkCleanHostTestCases() []checkCleanHostTestCase {
	return []checkCleanHostTestCase{
		newCheckCleanHostTestCase("name and port",
			"Example.COM:8443", "example.com", "8443"),
		newCheckCleanHostTestCase("IPv4 without port",
			"192.0.2.1", "192.0.2.1", ""),
		newCheckCleanHostTestCase("IPv6 bracketed",
			"[2001:DB8::1]:443", "[2001:db8::1]", "443"),
		newCheckCleanHostTestCase("empty port trimmed",
			"example.com:", "example.com", ""),
		newCheckCleanHostTestCase("IPv6 empty port trimmed",
			"[::1]:", "[::1]", ""),
		newCheckCleanHostErrTestCase("port alone",
			":443", errMissingHost),
		newCheckCleanHostErrTestCase("colon alone",
			":", errMissingHost),
		newCheckCleanHostErrTestCase("IPv6 without brackets",
			"::1", errTooManyColons),
	}
}

func TestCheckCleanHost(t *testing.T) {
	core.RunTestCases(t, checkCleanHostTestCases())
}
