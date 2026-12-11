package web

// cspell:words Fevil

import (
	"net"
	"net/url"
	"strings"

	"darvaza.org/core"

	"darvaza.org/x/fs"
)

// errMissingHost is the reason CleanURL gives for refusing a URL
// naming no host.
const errMissingHost = core.StringError("missing host")

// errTooManyColons is the reason CleanURL gives for refusing a URL
// whose authority holds more than one ":" outside brackets.
const errTooManyColons = core.StringError("too many colons in address")

// errInvalidPort is the reason CleanURL gives for refusing a URL
// whose port is 0.
const errInvalidPort = core.StringError("invalid port")

// Clean normalises a URL path.
//
// Backslashes are replaced with forward slashes before reduction
// (matching WHATWG URL-path normalisation); the path is then
// reduced with fs.Clean, and any leading rooted /.. escape
// components are stripped so the cleaned result can't escape
// above the root. A trailing slash on the input is preserved.
//
// The input must be a path, not a full URL: Clean does not
// parse scheme or authority, so "http://evil.com/x" reduces as
// a path and becomes "http:/evil.com/x". Literal /.. is
// stripped; URL-encoded variants (for example %2e%2e) are not
// decoded and pass through verbatim.
//
// The second return is false when leading rooted /.. blocks
// had to be discarded — a signal that the input attempted to
// escape above the root. Backslash normalisation and fs.Clean's
// own reduction don't flip it.
func Clean(path string) (string, bool) {
	path = strings.ReplaceAll(path, `\`, "/")
	// Trailing-slash check runs on the post-ReplaceAll path, so
	// input ending in `\` is treated as trailing-slash input.
	trailing := len(path) > 1 && strings.HasSuffix(path, "/")

	cleaned, _ := fs.Clean(path)

	ok := true
	for strings.HasPrefix(cleaned, "/../") {
		cleaned = cleaned[3:]
		ok = false
	}
	// The loop can't remove a terminal /.. on its own: the
	// "/../" prefix match requires a following slash. Handle
	// the bare "/.." case here.
	if cleaned == "/.." {
		cleaned = "/"
		ok = false
	}

	if trailing && !strings.HasSuffix(cleaned, "/") {
		cleaned += "/"
	}
	return cleaned, ok
}

// CleanURL normalises a URL reference. The host is validated and
// put in its canonical ASCII form through core.SplitAddrPortASCII,
// and its port stripped when it is empty or matches the scheme's
// known default (http/ws → 80, https/wss → 443, ftp → 21). Scheme
// is preserved verbatim; the path is reduced through Clean.
//
// Leading rooted /.. is silently stripped from the path —
// browser URL resolution clamps /.. at root, and CleanURL
// mirrors that semantics rather than signalling escape
// attempts to the caller.
//
// CleanURL changes how s is written, not where it points:
// "https://evil.com/foo" comes back as it is. When s comes from
// untrusted input, the caller must validate origin or scheme
// before calling.
//
// Returns a non-nil error when url.Parse rejects the input,
// core.SplitAddrPortASCII rejects the host or port, the URL
// names no host under a scheme with a known default port, or the
// authority holds more than one ":" outside brackets, has a colon
// or an "@" but no host, or has port 0.
func CleanURL(s string) (string, error) {
	u, err := url.Parse(s)
	if err != nil {
		return "", err
	}
	switch {
	case u.Host != "":
		host, err := doCleanHost(u)
		if err != nil {
			return "", err
		}
		u.Host = host
	case u.User != nil:
		// an "@" but no host
		return "", addrErr(u.Redacted(), errMissingHost)
	case needsHost(u.Scheme):
		// no host, under a scheme with a known default port
		return "", addrErr(u.Redacted(), errMissingHost)
	default:
		// no authority, or an empty one, under a scheme with no
		// known default port or under no scheme, as in "file:///x"
		// or "/x"
	}
	if u.Path == "" {
		return u.String(), nil
	}
	// Clean's ok discarded: browser /..-clamping semantics,
	// see doc comment above.
	cleaned, _ := Clean(u.Path)
	if cleaned != u.Path {
		u.Path = cleaned
		// Force re-encoding from Path. Otherwise u.String()
		// reuses RawPath and our cleaning is invisible on
		// inputs like "/%2Fevil.com".
		u.RawPath = ""
	}
	return u.String(), nil
}

// doCleanHost normalises the host[:port] of u for CleanURL. It
// validates the host and port through checkCleanHost, drops the
// port when it matches the scheme's known default, and joins
// what remains.
//
// Returns a non-nil error when checkCleanHost rejects the
// authority, surfaced to CleanURL's caller, not swallowed. A
// refusal that names no address of its own names u instead, with
// its password masked.
func doCleanHost(u *url.URL) (string, error) {
	host, port, err := checkCleanHost(u.Host)
	switch {
	case err != nil:
		// bad host or port
		return "", addrErr(u.Redacted(), err)
	case port == "", port == defaultPortFor(u.Scheme):
		// no port, or the scheme's default
		return host, nil
	default:
		// host and port
		return host + ":" + port, nil
	}
}

// checkCleanHost splits hostPort through core.SplitAddrPortASCII,
// which validates the host and port and puts the host in its
// canonical ASCII form. An empty port is dropped before the split.
// It returns the host as a URL authority writes it, an IPv6
// address in brackets, and refuses an authority with more than one
// ":" outside brackets, as an IPv6 address needs them, one with a
// colon but no host and one with port 0, whose refusal names the
// host and port.
func checkCleanHost(hostPort string) (host, port string, err error) {
	switch {
	case !strings.HasPrefix(hostPort, "[") && strings.Count(hostPort, ":") > 1:
		// more than one ":" outside brackets, as an IPv6
		// address without them gives
		return "", "", errTooManyColons
	case hostPort == ":":
		// a colon alone
		return "", "", errMissingHost
	default:
		// url.Parse keeps the ":" of an empty port, as in
		// "http://example.com:/x"
		hostPort = strings.TrimSuffix(hostPort, ":")
	}
	addr, host, port, err := core.SplitAddrPortASCII(hostPort)
	switch {
	case err != nil:
		// bad host or port
		return "", "", err
	case host == "":
		// missing host
		return "", "", errMissingHost
	case port == "0":
		// port 0, which the split returns without its padding,
		// named by the host and port as given
		return "", "", addrErr(hostPort, errInvalidPort)
	case addr.Is6():
		// IPv6 address, with or without a port
		return "[" + host + "]", port, nil
	default:
		// IPv4 address or name, with or without a port
		return host, port, nil
	}
}

// needsHost tells whether CleanURL requires a URL of the scheme to
// name a host, which it does for a scheme with a known default port.
func needsHost(scheme string) bool {
	return defaultPortFor(scheme) != ""
}

// addrErr returns err when it is a *net.AddrError already, or a
// new one naming addr with err as the reason, and nil for a nil
// err.
func addrErr(addr string, err error) *net.AddrError {
	switch e := err.(type) {
	case nil:
		// nothing to wrap
		return nil
	case *net.AddrError:
		// names its own address; a typed nil stays nil
		return e
	default:
		// a reason, named by addr
		return &net.AddrError{Err: err.Error(), Addr: addr}
	}
}

// defaultPortFor returns the port a URL of the scheme takes when the
// URL names none, or "" for a scheme it knows no default port for,
// the empty one included.
func defaultPortFor(scheme string) string {
	switch scheme {
	case "http", "ws":
		return "80"
	case "https", "wss":
		return "443"
	case "ftp":
		return "21"
	default:
		// a scheme with no known default port
		return ""
	}
}
