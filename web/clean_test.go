package web_test

// cspell:words Fevil

import (
	"strings"
	"testing"

	"darvaza.org/core"

	"darvaza.org/x/web"
)

var (
	_ core.TestCase = cleanTestCase{}
	_ core.TestCase = cleanURLTestCase{}
	_ core.TestCase = cleanURLPasswordTestCase{}
)

type cleanTestCase struct {
	name string
	path string
	out  string
	ok   bool
}

func (tc cleanTestCase) Name() string {
	return tc.name
}

func (tc cleanTestCase) Test(t *testing.T) {
	s, ok := web.Clean(tc.path)
	core.AssertEqual(t, tc.out, s, "cleaned")
	core.AssertEqual(t, tc.ok, ok, "ok")
}

func newCleanTestCase(name, path, out string, ok bool) cleanTestCase {
	return cleanTestCase{
		name: name,
		path: path,
		out:  out,
		ok:   ok,
	}
}

func cleanTestCases() []cleanTestCase {
	return []cleanTestCase{
		// fs.Clean parity for ordinary paths.
		newCleanTestCase("empty", "", ".", true),
		newCleanTestCase("dot", ".", ".", true),
		newCleanTestCase("single component", "a", "a", true),
		newCleanTestCase("two components", "a/b", "a/b", true),
		newCleanTestCase("double slash", "a//b", "a/b", true),
		newCleanTestCase("self-cancel", "a/..", ".", true),
		newCleanTestCase("cancel and continue", "a/../b", "b", true),
		newCleanTestCase("root", "/", "/", true),
		newCleanTestCase("rooted single", "/a", "/a", true),
		newCleanTestCase("rooted trailing slash", "/a/", "/a/", true),
		newCleanTestCase("rooted cancel to root", "/a/..", "/", true),
		newCleanTestCase("rooted two", "/a/b", "/a/b", true),
		newCleanTestCase("rooted cancel", "/a/b/..", "/a", true),
		newCleanTestCase("rooted cancel and continue", "/a/b/../foo", "/a/foo", true),
		// WHATWG backslash normalisation: \ becomes / before fs.Clean.
		newCleanTestCase("backslash root", `/\`, "/", true),
		newCleanTestCase("protocol-relative backslash", `/\evil.com`, "/evil.com", true),
		newCleanTestCase("protocol-relative backslash with path",
			`/\evil.com/path`, "/evil.com/path", true),
		newCleanTestCase("dot-backslash bypass", `/./\evil.com`, "/evil.com", true),
		newCleanTestCase("dotdot-backslash bypass",
			`/a/../\evil.com`, "/evil.com", true),
		// Protocol-relative shapes flatten via fs.Clean's empty-leading drop.
		newCleanTestCase("double slash root", "//", "/", true),
		newCleanTestCase("protocol-relative slash", "//evil.com", "/evil.com", true),
		newCleanTestCase("protocol-relative slash with path",
			"//evil.com/path", "/evil.com/path", true),
		// /.. escape stripping — ok=false signals discarded blocks.
		newCleanTestCase("escape root", "/..", "/", false),
		newCleanTestCase("escape root trailing", "/../", "/", false),
		newCleanTestCase("escape root twice", "/../..", "/", false),
		newCleanTestCase("escape then path", "/../evil.com", "/evil.com", false),
		newCleanTestCase("escape then path with trailing",
			"/../foo/", "/foo/", false),
		newCleanTestCase("escape twice then path",
			"/../../evil.com", "/evil.com", false),
		newCleanTestCase("escape three deep",
			"/../../../x", "/x", false),
		newCleanTestCase("escape with trailing double slash",
			"/../..//", "/", false),
		newCleanTestCase("dotdot prefix of filename",
			"/..foo", "/..foo", true),
		// Relative escape: fs.Clean leaves it; we don't strip (not /..).
		newCleanTestCase("relative dotdot", "..", "..", true),
		newCleanTestCase("relative dotdot trailing", "../", "../", true),
		newCleanTestCase("relative dotdot with path", "../a", "../a", true),
		// ok invariant: non-/.. reductions keep ok=true even
		// when the output differs from the input.
		newCleanTestCase("ok-invariant backslash normalisation",
			`/a\b`, "/a/b", true),
		newCleanTestCase("ok-invariant fs.Clean reduction",
			"/a/b/../c", "/a/c", true),
		// Pathological inputs: documented, not guarded against.
		newCleanTestCase("carriage return passes through",
			"/a\rb", "/a\rb", true),
		newCleanTestCase("newline passes through",
			"/a\nb", "/a\nb", true),
		newCleanTestCase("null byte passes through",
			"/a\x00b", "/a\x00b", true),
		newCleanTestCase("URL-encoded dotdot not decoded",
			"/%2e%2e/evil.com", "/%2e%2e/evil.com", true),
		newCleanTestCase("full URL input mangled",
			"http://evil.com/foo", "http:/evil.com/foo", true),
	}
}

func TestClean(t *testing.T) {
	core.RunTestCases(t, cleanTestCases())
}

type cleanURLTestCase struct {
	name        string
	in          string
	out         string
	errContains string
	wantErr     bool
}

func (tc cleanURLTestCase) Name() string {
	return tc.name
}

func (tc cleanURLTestCase) Test(t *testing.T) {
	s, err := web.CleanURL(tc.in)
	core.AssertEqual(t, tc.out, s, "cleaned")
	if tc.wantErr {
		core.AssertMustError(t, err, "err expected")
		core.AssertContains(t, err.Error(), tc.errContains, "err")
	} else {
		core.AssertNoError(t, err, "err unexpected")
	}
}

func newCleanURLTestCase(name, in, out string) cleanURLTestCase {
	return cleanURLTestCase{
		name:        name,
		in:          in,
		out:         out,
		errContains: "",
		wantErr:     false,
	}
}

func newCleanURLErrorTestCase(name, in, errContains string) cleanURLTestCase {
	if errContains == "" {
		panic("newCleanURLErrorTestCase: empty errContains")
	}
	return cleanURLTestCase{
		name:        name,
		in:          in,
		out:         "",
		errContains: errContains,
		wantErr:     true,
	}
}

// newCleanURLHostErrorTestCase is a row whose input is
// https://<hostPort>/x and whose error names hostPort.
func newCleanURLHostErrorTestCase(name, hostPort string) cleanURLTestCase {
	return newCleanURLErrorTestCase(name, "https://"+hostPort+"/x", hostPort)
}

// newCleanURLInputErrorTestCase is a row whose error names its
// input whole.
func newCleanURLInputErrorTestCase(name, in string) cleanURLTestCase {
	return newCleanURLErrorTestCase(name, in, in)
}

func cleanURLTestCases() []cleanURLTestCase {
	return []cleanURLTestCase{
		// Path-only inputs: identical to Clean.
		newCleanURLTestCase("plain rooted", "/foo", "/foo"),
		newCleanURLTestCase("rooted trailing slash", "/foo/", "/foo/"),
		newCleanURLTestCase("rooted reduce", "/a/../b", "/b"),
		// Backslash normalisation on the path component.
		newCleanURLTestCase("protocol-relative backslash",
			`/\evil.com`, "/evil.com"),
		newCleanURLTestCase("dotdot-backslash bypass",
			`/a/../\evil.com`, "/evil.com"),
		// Browser /..-clamp: leading /.. silently stripped.
		newCleanURLTestCase("escape root", "/..", "/"),
		newCleanURLTestCase("escape then path", "/../evil.com", "/evil.com"),
		newCleanURLTestCase("escape twice", "/../../evil.com", "/evil.com"),
		// Full URL: scheme + authority preserved, path cleaned.
		newCleanURLTestCase("absolute URL clean path",
			"https://sso.example.com/login", "https://sso.example.com/login"),
		newCleanURLTestCase("absolute URL path escape stripped",
			"https://x.com/../y", "https://x.com/y"),
		newCleanURLTestCase("absolute URL backslash in path",
			`https://x.com/a\b`, "https://x.com/a/b"),
		// Protocol-relative with authority: caller intent, pass through.
		newCleanURLTestCase("protocol-relative authority",
			"//evil.com", "//evil.com"),
		newCleanURLTestCase("protocol-relative authority with path",
			"//evil.com/a/../b", "//evil.com/b"),
		newCleanURLTestCase("protocol-relative authority with leading escape",
			"//evil.com/../x", "//evil.com/x"),
		// Percent-encoded interpretation vector: %2F decodes to /,
		// path becomes "//evil.com", fs.Clean collapses empty-leading.
		newCleanURLTestCase("percent-encoded slash vector",
			"/%2Fevil.com", "/evil.com"),
		// Percent-encoded benign: Path unchanged, RawPath preserved.
		newCleanURLTestCase("percent-encoded benign preserved",
			"/a%2Fb", "/a%2Fb"),
		// Query and fragment survive around path cleaning.
		newCleanURLTestCase("query preserved",
			"/foo?q=a/../b", "/foo?q=a/../b"),
		newCleanURLTestCase("fragment preserved",
			"/foo#bar", "/foo#bar"),
		newCleanURLTestCase("query and fragment around clean",
			"/a/../b?x=1#y", "/b?x=1#y"),
		// Host normalisation: lowercase, default-port strip.
		newCleanURLTestCase("uppercase host lowercased",
			"https://Example.COM/path", "https://example.com/path"),
		newCleanURLTestCase("https default port stripped",
			"https://example.com:443/x", "https://example.com/x"),
		newCleanURLTestCase("http default port stripped",
			"http://example.com:80/", "http://example.com/"),
		newCleanURLTestCase("non-default port preserved",
			"https://example.com:8443/x", "https://example.com:8443/x"),
		newCleanURLTestCase("ws default port stripped",
			"ws://example.com:80/x", "ws://example.com/x"),
		newCleanURLTestCase("wss default port stripped",
			"wss://example.com:443/x", "wss://example.com/x"),
		newCleanURLTestCase("ftp default port stripped",
			"ftp://example.com:21/x", "ftp://example.com/x"),
		newCleanURLTestCase("IPv4 default port stripped",
			"http://192.168.1.1:80/x", "http://192.168.1.1/x"),
		newCleanURLTestCase("IPv4 non-default port preserved",
			"https://192.168.1.1:8080/x", "https://192.168.1.1:8080/x"),
		newCleanURLTestCase("IPv6 default port stripped",
			"https://[::1]:443/x", "https://[::1]/x"),
		newCleanURLTestCase("IPv6 non-default port preserved",
			"https://[::1]:8080/x", "https://[::1]:8080/x"),
		// An empty port, whose ":" url.Parse keeps, is dropped.
		newCleanURLTestCase("empty port dropped",
			"http://example.com:/x", "http://example.com/x"),
		newCleanURLTestCase("IPv6 empty port dropped",
			"https://[::1]:/x", "https://[::1]/x"),
		newCleanURLTestCase("protocol-relative empty port dropped",
			"//example.com:/x", "//example.com/x"),
		newCleanURLTestCase("IPv6 canonicalised",
			"https://[2001:0DB8::0001]/x", "https://[2001:db8::1]/x"),
		// An unspecified address is kept as given.
		newCleanURLTestCase("unspecified IPv4 preserved",
			"https://0.0.0.0/x", "https://0.0.0.0/x"),
		newCleanURLTestCase("unspecified IPv6 preserved",
			"https://[::]/x", "https://[::]/x"),
		newCleanURLTestCase("protocol-relative host lowercased",
			"//Example.COM/x", "//example.com/x"),
		// Labels with '_' or '--' pass through as given.
		newCleanURLTestCase("underscore label",
			"https://_dmarc.example.com/x",
			"https://_dmarc.example.com/x"),
		newCleanURLTestCase("double hyphen label",
			"https://ab--c.example/x", "https://ab--c.example/x"),
		// IDN normalisation: punycode / raw Unicode / mixed-case
		// punycode all converge on lowercase punycode on output
		// — the canonical wire form for IDN in URL hosts.
		newCleanURLTestCase("IDN punycode lowercased",
			"https://xn--fsqu00a.example/x",
			"https://xn--fsqu00a.example/x"),
		newCleanURLTestCase("IDN punycode uppercase folded",
			"https://XN--FSQU00A.example/x",
			"https://xn--fsqu00a.example/x"),
		newCleanURLTestCase("IDN raw Unicode converted to punycode",
			"https://例子.example/x",
			"https://xn--fsqu00a.example/x"),
		// A host UTS 46 maps into an IP address comes back as that
		// address.
		newCleanURLTestCase("full-width IPv4",
			"https://１２７．０．０．１/x", "https://127.0.0.1/x"),
		// Userinfo round-trip: username:password should pass
		// through untouched, host component still lowercased.
		newCleanURLTestCase("userinfo preserved host lowercased",
			"https://user:pass@Example.COM/x",
			"https://user:pass@example.com/x"),
		// Empty input: url.Parse accepts, no host/path work to do.
		newCleanURLTestCase("empty input", "", ""),
		// A scheme with no known default port keeps its port.
		newCleanURLTestCase("unknown scheme port preserved",
			"unknown://example.com:1234/x", "unknown://example.com:1234/x"),
		// A scheme's default port is kept under another scheme, or
		// with no scheme.
		newCleanURLTestCase("https default port under http preserved",
			"http://example.com:443/x", "http://example.com:443/x"),
		newCleanURLTestCase("http default port under https preserved",
			"https://example.com:80/x", "https://example.com:80/x"),
		newCleanURLTestCase("protocol-relative default port preserved",
			"//example.com:80/x", "//example.com:80/x"),
		// No host, under a scheme with no known default port.
		newCleanURLTestCase("file empty authority preserved",
			"file:///x", "file:///x"),
		// Error path: url.Parse rejects the input.
		newCleanURLErrorTestCase("invalid percent escape", "/%ZZ", "%ZZ"),
		// Error path: SplitAddrPortASCII rejects a trailing dot.
		newCleanURLHostErrorTestCase("trailing dot host rejected",
			"example.com."),
		// Error path: url.Parse accepts but SplitAddrPortASCII
		// rejects the host shape (leading dot).
		newCleanURLErrorTestCase("host starts with dot", "//.com/x", ".com"),
		// Error path: url.Parse accepts but SplitAddrPortASCII
		// rejects a name whose last label is a number.
		newCleanURLHostErrorTestCase("numeric last label rejected",
			"name.1"),
		// Error path: an authority with a colon but no host.
		newCleanURLInputErrorTestCase("missing host rejected",
			"https://:443/x"),
		newCleanURLInputErrorTestCase("colon alone rejected",
			"https://:/x"),
		// Error path: an authority with an "@" but no host.
		newCleanURLInputErrorTestCase("userinfo without host rejected",
			"https://user@/x"),
		newCleanURLInputErrorTestCase("ftp userinfo without host rejected",
			"ftp://user@/x"),
		newCleanURLInputErrorTestCase("protocol-relative @ without host rejected",
			"//@/x"),
		// Error path: a URL naming no host under a scheme with a
		// known default port, through an empty authority or no
		// authority at all.
		newCleanURLInputErrorTestCase("empty authority rejected",
			"https:///x"),
		newCleanURLInputErrorTestCase("ws empty authority rejected",
			"ws:///x"),
		newCleanURLErrorTestCase("empty authority without path rejected",
			"https://", "https:"),
		newCleanURLInputErrorTestCase("scheme alone rejected", "https:"),
		newCleanURLInputErrorTestCase("path after scheme rejected",
			"https:/x"),
		newCleanURLInputErrorTestCase("opaque reference rejected",
			"https:x"),
		newCleanURLInputErrorTestCase("ftp empty authority rejected",
			"ftp:///x"),
		newCleanURLInputErrorTestCase("ftp path after scheme rejected",
			"ftp:/x"),
		newCleanURLInputErrorTestCase("ftp opaque reference rejected",
			"ftp:x"),
		// Error path: an IPv6 address needs brackets in a URL
		// authority; net/url reads the text after the last ":" as
		// the port.
		newCleanURLInputErrorTestCase("IPv6 without brackets rejected",
			"https://::1/x"),
		newCleanURLInputErrorTestCase("IPv6 without brackets and a port rejected",
			"http://2001:db8::1:8080/x"),
		newCleanURLInputErrorTestCase("IPv6 without brackets ending in colons rejected",
			"https://fe80::/x"),
		// Error path: more than one ":" outside brackets, as an
		// empty port after another ":" gives.
		newCleanURLInputErrorTestCase("two trailing colons rejected",
			"https://example.com::/x"),
		// Error path: url.Parse accepts the port but it's out of
		// the 0-65535 range; SplitAddrPortASCII rejects.
		newCleanURLHostErrorTestCase("port out of range",
			"example.com:99999"),
		// Error path: url.Parse accepts port 0, which is invalid in
		// a URL as nothing can answer it; CleanURL rejects.
		newCleanURLHostErrorTestCase("port 0 rejected",
			"example.com:0"),
		newCleanURLHostErrorTestCase("padded port 0 rejected",
			"example.com:00"),
		// Error path: SplitAddrPortASCII rejects a label over the
		// 63-byte DNS limit, in Unicode as in punycode.
		newCleanURLHostErrorTestCase("Unicode label too long",
			strings.Repeat("日", 100)+".example"),
		// Error path: SplitAddrPortASCII rejects a label of 63
		// bytes in UTF-8 whose punycode A-label exceeds the limit.
		newCleanURLHostErrorTestCase("label too long after punycode",
			"日本語ドメイン名例子測試網站電腦資訊伺服器.example"),
	}
}

func TestCleanURL(t *testing.T) {
	core.RunTestCases(t, cleanURLTestCases())
}

// cleanURLPasswordTestCase checks that the error of a URL CleanURL
// refuses doesn't hold the password of the URL's userinfo.
type cleanURLPasswordTestCase struct {
	name     string
	in       string
	password string
}

func (tc cleanURLPasswordTestCase) Name() string {
	return tc.name
}

func (tc cleanURLPasswordTestCase) Test(t *testing.T) {
	_, err := web.CleanURL(tc.in)
	core.AssertMustError(t, err, "error")
	core.AssertNotContain(t, err.Error(), tc.password, "password")
}

func newCleanURLPasswordTestCase(name, in, password string) cleanURLPasswordTestCase {
	return cleanURLPasswordTestCase{
		name:     name,
		in:       in,
		password: password,
	}
}

func cleanURLPasswordTestCases() []cleanURLPasswordTestCase {
	return []cleanURLPasswordTestCase{
		// CleanURL's own refusal names the URL.
		newCleanURLPasswordTestCase("missing host",
			"https://user:secret@:443/x", "secret"),
		// core.SplitAddrPortASCII's refusal names the host and port.
		newCleanURLPasswordTestCase("port out of range",
			"https://user:secret@example.com:99999/x", "secret"),
	}
}

func TestCleanURLPassword(t *testing.T) {
	core.RunTestCases(t, cleanURLPasswordTestCases())
}
