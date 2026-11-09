package x509utils_test

// cspell:words fsqu

import (
	"crypto/x509"
	"net"
	"net/url"
	"strings"
	"testing"

	"darvaza.org/core"

	"darvaza.org/x/tls/x509utils"
)

var (
	_ core.TestCase = hostnameTestCase{}
	_ core.TestCase = nameAsIPTestCase{}
	_ core.TestCase = nameAsKeyTestCase{}
	_ core.TestCase = nameAsSuffixTestCase{}
	_ core.TestCase = namesIPTestCase{}
	_ core.TestCase = namesTestCase{}
	_ core.TestCase = sanitizeNameTestCase{}
)

// nameAsIPTestCase exercises NameAsIP: an IP address, or a host UTS 46 maps
// into one, comes back without its port, normalised and in brackets, and
// a name, an invalid address or a port alone is refused.
type nameAsIPTestCase struct {
	input    string
	expected string
	name     string
}

func (tc nameAsIPTestCase) Name() string { return tc.name }

// wantRefused tells whether the row expects NameAsIP to refuse its input.
// Acceptance and a non-empty result are inseparable, so a row with an
// empty expected expects a refusal.
func (tc nameAsIPTestCase) wantRefused() bool {
	return tc.expected == ""
}

func (tc nameAsIPTestCase) Test(t *testing.T) {
	got, ok := x509utils.NameAsIP(tc.input)
	core.AssertEqual(t, tc.expected, got, "address")
	core.AssertEqual(t, !tc.wantRefused(), ok, "ok")
}

func newNameAsIPTestCase(name, input, expected string) nameAsIPTestCase {
	return nameAsIPTestCase{
		input:    input,
		expected: mustNotZero(expected, "nameAsIPTestCase: every accepted row must state the address it gives"),
		name:     name,
	}
}

func newNameAsIPTestCaseRefused(name, input string) nameAsIPTestCase {
	return nameAsIPTestCase{
		input:    input,
		expected: "",
		name:     name,
	}
}

func nameAsIPTestCases() []nameAsIPTestCase {
	return core.S(
		newNameAsIPTestCaseRefused("hostname", "a.b.c"),
		newNameAsIPTestCase("bare zero", "0", "[0.0.0.0]"),
		newNameAsIPTestCase("IPv4", "1.2.3.4", "[1.2.3.4]"),
		// A host UTS 46 maps into an IP address comes back as that address.
		newNameAsIPTestCase("full-width IPv4", "１２７．０．０．１",
			"[127.0.0.1]"),
		newNameAsIPTestCaseRefused("overflow octet", "1.2.3.400"),
		newNameAsIPTestCase("IPv6 unspecified", "::", "[::]"),
		newNameAsIPTestCase("IPv4-mapped IPv6", "::ffff:1.2.3.4", "[1.2.3.4]"),
		newNameAsIPTestCase("zoned link-local", "fe80::1%eth0", "[fe80::1]"),
		// The port and brackets come off an address.
		newNameAsIPTestCase("bracketed IPv6", "[::1]", "[::1]"),
		newNameAsIPTestCase("IPv4 with port", "1.2.3.4:443", "[1.2.3.4]"),
		newNameAsIPTestCase("IPv6 with port", "[::1]:443", "[::1]"),
		// A port alone names no address.
		newNameAsIPTestCaseRefused("port only", ":443"),
		newNameAsIPTestCaseRefused("FQDN", "foo.example.org"),
	)
}

func TestNameAsIP(t *testing.T) {
	core.RunTestCases(t, nameAsIPTestCases())
}

// nameAsKeyTestCase exercises NameAsKey: the port is stripped, a name comes
// back case-folded, an IP address normalised and in brackets, and an empty
// or invalid host, or an invalid port, is refused.
type nameAsKeyTestCase struct {
	input    string
	expected string
	name     string
}

func (tc nameAsKeyTestCase) Name() string { return tc.name }

// wantRefused tells whether the row expects NameAsKey to refuse its input.
// Acceptance and a non-empty result are inseparable, so a row with an
// empty expected expects a refusal.
func (tc nameAsKeyTestCase) wantRefused() bool {
	return tc.expected == ""
}

func (tc nameAsKeyTestCase) Test(t *testing.T) {
	got, ok := x509utils.NameAsKey(tc.input)
	core.AssertEqual(t, tc.expected, got, "key")
	core.AssertEqual(t, !tc.wantRefused(), ok, "ok")
}

func newNameAsKeyTestCase(name, input, expected string) nameAsKeyTestCase {
	return nameAsKeyTestCase{
		input:    input,
		expected: mustNotZero(expected, "nameAsKeyTestCase: every accepted row must state the key it gives"),
		name:     name,
	}
}

func newNameAsKeyTestCaseRefused(name, input string) nameAsKeyTestCase {
	return nameAsKeyTestCase{
		input:    input,
		expected: "",
		name:     name,
	}
}

func nameAsKeyTestCases() []nameAsKeyTestCase {
	return core.S(
		newNameAsKeyTestCase("name with port", "Mixed.Case.ORG:443",
			"mixed.case.org"),
		newNameAsKeyTestCase("bracketed name", "[Example.COM]:443",
			"example.com"),
		// An international name comes back in the ASCII form certificates
		// carry, whichever spelling it arrives in.
		newNameAsKeyTestCase("punycode name", "xn--fsqu00a.example",
			"xn--fsqu00a.example"),
		newNameAsKeyTestCase("international name", "例子.example",
			"xn--fsqu00a.example"),
		// An IP address comes back in brackets, the form Names stores.
		newNameAsKeyTestCase("IPv4", "1.2.3.4", "[1.2.3.4]"),
		newNameAsKeyTestCase("IPv4 with port", "203.0.113.7:443",
			"[203.0.113.7]"),
		newNameAsKeyTestCase("IPv6 with port", "[2001:DB8::1]:443",
			"[2001:db8::1]"),
		newNameAsKeyTestCase("IPv6 without brackets", "2001:DB8::1",
			"[2001:db8::1]"),
		newNameAsKeyTestCase("IPv4-mapped IPv6", "[::ffff:1.2.3.4]:443",
			"[1.2.3.4]"),
		newNameAsKeyTestCase("IPv6 zone", "[fe80::1%eth0]:443",
			"[fe80::1]"),
		newNameAsKeyTestCaseRefused("invalid host", "foo%bar.example"),
		newNameAsKeyTestCaseRefused("port only", ":443"),
		newNameAsKeyTestCaseRefused("port 65536", "example.com:65536"),
		newNameAsKeyTestCaseRefused("empty", ""),
	)
}

func TestNameAsKey(t *testing.T) {
	core.RunTestCases(t, nameAsKeyTestCases())
}

// nameAsSuffixTestCase exercises NameAsSuffix: the name is reduced to the
// dotted suffix after its first label, accepted only when that suffix is
// longer than a lone dot.
type nameAsSuffixTestCase struct {
	input    string
	expected string
	name     string
}

func (tc nameAsSuffixTestCase) Name() string { return tc.name }

// wantRefused tells whether the row expects NameAsSuffix to refuse its input.
// A suffix is accepted only when longer than a lone dot, so a row whose
// expected is empty or a lone dot expects a refusal: "a." yields "." yet
// is refused.
func (tc nameAsSuffixTestCase) wantRefused() bool {
	return len(tc.expected) <= 1
}

func (tc nameAsSuffixTestCase) Test(t *testing.T) {
	got, ok := x509utils.NameAsSuffix(tc.input)
	core.AssertEqual(t, tc.expected, got, "suffix")
	core.AssertEqual(t, !tc.wantRefused(), ok, "ok")
}

func newNameAsSuffixTestCase(name, input,
	expected string) nameAsSuffixTestCase {
	if len(expected) <= 1 {
		panic("nameAsSuffixTestCase: every accepted row must state a suffix longer than a lone dot")
	}
	return nameAsSuffixTestCase{
		input:    input,
		expected: expected,
		name:     name,
	}
}

// newNameAsSuffixTestCaseRefused takes the suffix a refused row still
// gives, empty or a lone dot.
func newNameAsSuffixTestCaseRefused(name, input,
	expected string) nameAsSuffixTestCase {
	if len(expected) > 1 {
		panic("nameAsSuffixTestCase: a refused row gives no suffix longer than a lone dot")
	}
	return nameAsSuffixTestCase{
		input:    input,
		expected: expected,
		name:     name,
	}
}

func nameAsSuffixTestCases() []nameAsSuffixTestCase {
	return core.S(
		newNameAsSuffixTestCase("dotted host", "foo.example.com",
			".example.com"),
		newNameAsSuffixTestCaseRefused("leading dot", ".example.com", ""),
		newNameAsSuffixTestCase("two labels", "a.b.c", ".b.c"),
		newNameAsSuffixTestCaseRefused("leading dot two labels", ".b.c", ""),
		newNameAsSuffixTestCase("single inner label", "b.c", ".c"),
		newNameAsSuffixTestCaseRefused("leading dot one label", ".c", ""),
		newNameAsSuffixTestCaseRefused("bare label", "c", ""),
		// idx>0 yields a lone dot, which fails the len>1 gate: a non-empty
		// result with ok=false, a refusal wantRefused reads from the length.
		newNameAsSuffixTestCaseRefused("trailing dot", "a.", "."),
		newNameAsSuffixTestCaseRefused("empty", "", ""),
	)
}

func TestNameAsSuffix(t *testing.T) {
	core.RunTestCases(t, nameAsSuffixTestCases())
}

// sanitizeNameTestCase exercises SanitizeName: the name is split from its
// optional port and case-folded to the form Names stores under (RFC 6125),
// an international name in its ASCII form, with IP addresses normalised.
type sanitizeNameTestCase struct {
	input    string
	expected string
	name     string
}

func (tc sanitizeNameTestCase) Name() string { return tc.name }

// wantRefused tells whether the row expects SanitizeName to refuse its input.
// Acceptance and a non-empty result are inseparable, so a row with an
// empty expected expects a refusal.
func (tc sanitizeNameTestCase) wantRefused() bool {
	return tc.expected == ""
}

func (tc sanitizeNameTestCase) Test(t *testing.T) {
	got, ok := x509utils.SanitizeName(tc.input)
	core.AssertEqual(t, tc.expected, got, "name")
	core.AssertEqual(t, !tc.wantRefused(), ok, "ok")
}

func newSanitizeNameTestCase(name, input,
	expected string) sanitizeNameTestCase {
	return sanitizeNameTestCase{
		input:    input,
		expected: mustNotZero(expected, "sanitizeNameTestCase: every accepted row must state the name it gives"),
		name:     name,
	}
}

func newSanitizeNameTestCaseRefused(name, input string) sanitizeNameTestCase {
	return sanitizeNameTestCase{
		input:    input,
		expected: "",
		name:     name,
	}
}

func sanitizeNameTestCases() []sanitizeNameTestCase {
	label63 := strings.Repeat("a", 63)
	label64 := label63 + "a"
	name253 := strings.Join(core.S(label63, label63, label63, label63[2:]), ".")
	name254 := name253 + "a"

	return core.S(
		// DNS names are case-insensitive (RFC 6125): an uppercase query
		// folds to the lower-cased form Names stores under.
		newSanitizeNameTestCase("uppercase host", "WWW.EXAMPLE.COM",
			"www.example.com"),
		newSanitizeNameTestCase("lowercase host", "www.example.com",
			"www.example.com"),
		newSanitizeNameTestCase("mixed case with port", "Mixed.Case.ORG:443",
			"mixed.case.org"),
		// An international name comes back in the ASCII form certificates
		// carry, whichever spelling it arrives in.
		newSanitizeNameTestCase("punycode name", "xn--fsqu00a.example",
			"xn--fsqu00a.example"),
		newSanitizeNameTestCase("punycode uppercase", "XN--FSQU00A.example",
			"xn--fsqu00a.example"),
		newSanitizeNameTestCase("international name", "例子.example",
			"xn--fsqu00a.example"),
		// A label holds up to 63 octets, and a name up to 253.
		newSanitizeNameTestCase("63-octet label", label63, label63),
		newSanitizeNameTestCase("253-octet name", name253, name253),
		newSanitizeNameTestCaseRefused("64-octet label", label64),
		newSanitizeNameTestCaseRefused("254-octet name", name254),
		// A name whose last label is a number is refused.
		newSanitizeNameTestCaseRefused("numeric name", "1234"),
		newSanitizeNameTestCaseRefused("numeric last label", "example.123"),
		newSanitizeNameTestCase("IPv4", "1.2.3.4", "1.2.3.4"),
		// A host UTS 46 maps into an IP address comes back as that address.
		newSanitizeNameTestCase("full-width IPv4", "１２７．０．０．１",
			"127.0.0.1"),
		newSanitizeNameTestCase("IPv6 with port", "[2001:DB8::1]:443",
			"2001:db8::1"),
		newSanitizeNameTestCase("IPv6 without brackets", "2001:DB8::1",
			"2001:db8::1"),
		newSanitizeNameTestCase("bracketed IPv6", "[::1]", "::1"),
		// Brackets come off a name as well as an address.
		newSanitizeNameTestCase("bracketed name", "[Example.COM]:443",
			"example.com"),
		// An IPv4-mapped address comes back as the IPv4 one, without its
		// zone.
		newSanitizeNameTestCase("IPv4-mapped IPv6 zone",
			"[::ffff:192.0.2.1%eth0]:443", "192.0.2.1"),
		// An IP scope zone is stripped on the IP branch by WithZone("").
		newSanitizeNameTestCase("IPv6 zone", "[fe80::1%eth0]:443",
			"fe80::1"),
		// The split refuses a name holding '%', so a name carries no
		// zone to strip.
		newSanitizeNameTestCaseRefused("percent in host", "foo%bar.example"),
		// A port alone names no host.
		newSanitizeNameTestCaseRefused("port only", ":443"),
		// A port is a decimal number up to 65535.
		newSanitizeNameTestCaseRefused("port 65536", "example.com:65536"),
		newSanitizeNameTestCaseRefused("word port", "example.com:http"),
		// A ':' is followed by a port.
		newSanitizeNameTestCaseRefused("missing port", "example.com:"),
		newSanitizeNameTestCaseRefused("bracketed missing port", "[::1]:"),
		// Brackets close, hold a host, and are followed by nothing or a
		// ':' and a port.
		newSanitizeNameTestCaseRefused("unclosed bracket", "[::1"),
		newSanitizeNameTestCaseRefused("empty brackets and port", "[]:443"),
		newSanitizeNameTestCaseRefused("character after bracket", "[::1]x"),
		newSanitizeNameTestCaseRefused("empty", ""),
	)
}

func TestSanitizeName(t *testing.T) {
	core.RunTestCases(t, sanitizeNameTestCases())
}

// namesTestCase exercises Names: DNS literals fold to lower case, wildcards
// become dotted patterns, and IP SANs are bracketed. The certificates are
// minted and re-parsed so their SANs are in the DER-canonical form the basic
// store feeds Names via cert.Leaf.
type namesTestCase struct {
	cert     *x509.Certificate
	name     string
	names    []string
	patterns []string
}

func (tc namesTestCase) Name() string { return tc.name }

func (tc namesTestCase) Test(t *testing.T) {
	names, patterns := x509utils.Names(tc.cert)
	core.AssertSliceEqual(t, tc.names, names, "names")
	core.AssertSliceEqual(t, tc.patterns, patterns, "patterns")
}

func newNamesTestCase(name string, cert *x509.Certificate,
	names, patterns []string) namesTestCase {
	return namesTestCase{
		cert:     cert,
		name:     name,
		names:    names,
		patterns: patterns,
	}
}

func namesTestCases(t *testing.T) []namesTestCase {
	dns := func(ds ...string) *x509.Certificate {
		return certSpec{cn: ds[0], dns: ds}.build(t).cert
	}
	ip := func(cn string, ips ...net.IP) *x509.Certificate {
		return certSpec{cn: cn, ips: ips}.build(t).cert
	}
	none := core.S[string]()

	return core.S(
		newNamesTestCase("DNS literal", dns("a.example.com"),
			core.S("a.example.com"), none),
		// RFC 6125: DNS names are case-insensitive; Names lower-cases them.
		newNamesTestCase("uppercase folds", dns("Foo.Example.COM"),
			core.S("foo.example.com"), none),
		// a wildcard becomes a dotted suffix pattern, not a literal name.
		newNamesTestCase("wildcard pattern", dns("*.example.com"),
			none, core.S(".example.com")),
		newNamesTestCase("literal and wildcard",
			dns("a.example.com", "*.example.com"),
			core.S("a.example.com"), core.S(".example.com")),
		newNamesTestCase("IPv4 bracketed",
			ip("host", net.ParseIP("1.2.3.4")),
			core.S("[1.2.3.4]"), none),
		newNamesTestCase("IPv6 bracketed",
			ip("host", net.ParseIP("2001:db8::1")),
			core.S("[2001:db8::1]"), none),
	)
}

func TestNames(t *testing.T) {
	core.RunTestCases(t, namesTestCases(t))
}

// TestNamesNil confirms a nil certificate yields no names rather than
// dereferencing into a panic.
func TestNamesNil(t *testing.T) {
	names, patterns := x509utils.Names(nil)
	core.AssertNil(t, names, "names")
	core.AssertNil(t, patterns, "patterns")
}

// TestNamesDropsAndDeduplicates covers splitDNSNames' empty-name drop, the
// SliceUnique deduplication, and appendIPAddresses' malformed-IP drop, using
// certificate literals so Names reads the SANs verbatim (a minted certificate
// could not carry an empty DNSName or a 3-byte IP address).
func TestNamesDropsAndDeduplicates(t *testing.T) {
	goodIP, err := core.ParseNetIP("1.2.3.4")
	core.AssertMustNoError(t, err, "parse IP")

	// a 3-byte address fails netip.AddrFromSlice and is dropped; the
	// parsed one is canonical (unmapped) and is bracketed.
	badIP := net.IP{1, 2, 3}

	cert := &x509.Certificate{
		DNSNames: []string{"a.example.com", "", "a.example.com", "*.example.com",
			"*.example.com"},
		IPAddresses: []net.IP{badIP, goodIP},
	}

	names, patterns := x509utils.Names(cert)
	core.AssertSliceEqual(t, core.S("a.example.com", "[1.2.3.4]"), names,
		"names")
	core.AssertSliceEqual(t, core.S(".example.com"), patterns, "patterns")
}

// TestNamesMappedIP confirms a 16-byte IPv4-mapped-IPv6 iPAddress SAN is
// stored under the canonical unmapped key ([1.2.3.4]), matching what the
// lookup paths produce for the same address, rather than [::ffff:1.2.3.4].
// A certificate literal carries the mapped SAN verbatim; a minted certificate
// would normalise it to a 4-byte SAN.
func TestNamesMappedIP(t *testing.T) {
	mapped := net.IP{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 1, 2, 3, 4}
	cert := &x509.Certificate{IPAddresses: []net.IP{mapped}}

	names, _ := x509utils.Names(cert)
	core.AssertSliceEqual(t, core.S("[1.2.3.4]"), names, "names")
}

// namesIPTestCase feeds appendIPAddresses (through the exported Names) IP SANs
// of every boundary length. netip.AddrFromSlice accepts only 4- and 16-byte
// slices, both of which yield a valid address, so nothing shorter or longer
// survives and no ok-but-invalid address exists. That is why appendIPAddresses
// needs no IsValid() guard: these rows produce the same output with or without
// it, and would catch a bad address leaking through if one ever could.
type namesIPTestCase struct {
	name  string
	ips   []net.IP
	names []string
}

func (tc namesIPTestCase) Name() string { return tc.name }

func (tc namesIPTestCase) Test(t *testing.T) {
	cert := &x509.Certificate{IPAddresses: tc.ips}
	names, _ := x509utils.Names(cert)
	core.AssertSliceEqual(t, tc.names, names, "names")
}

func newNamesIPTestCase(name string, ips []net.IP,
	names []string) namesIPTestCase {
	return namesIPTestCase{
		ips:   ips,
		names: names,
		name:  name,
	}
}

func namesIPTestCases() []namesIPTestCase {
	none := core.S[string]()
	return core.S(
		newNamesIPTestCase("nil element", core.S[net.IP](nil), none),
		newNamesIPTestCase("empty", []net.IP{{}}, none),
		newNamesIPTestCase("three bytes", []net.IP{{1, 2, 3}}, none),
		newNamesIPTestCase("IPv4", []net.IP{{1, 2, 3, 4}},
			core.S("[1.2.3.4]")),
		newNamesIPTestCase("five bytes", []net.IP{{1, 2, 3, 4, 5}}, none),
		newNamesIPTestCase("fifteen bytes", []net.IP{make([]byte, 15)}, none),
		newNamesIPTestCase("IPv4-mapped IPv6",
			[]net.IP{{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xff, 1, 2, 3, 4}},
			core.S("[1.2.3.4]")),
		newNamesIPTestCase("IPv6", []net.IP{net.ParseIP("2001:db8::1")},
			core.S("[2001:db8::1]")),
		newNamesIPTestCase("seventeen bytes", []net.IP{make([]byte, 17)}, none),
	)
}

func TestNamesIPLengths(t *testing.T) {
	core.RunTestCases(t, namesIPTestCases())
}

// hostnameTestCase exercises Hostname on a URL's host: the port is
// stripped, the case folded, an international name given in its ASCII
// form, and an IP address without brackets. An empty or invalid host, and
// a nil URL, are refused.
type hostnameTestCase struct {
	u        *url.URL
	expected string
	name     string
}

func (tc hostnameTestCase) Name() string { return tc.name }

// wantRefused tells whether the row expects Hostname to refuse its URL.
// Acceptance and a non-empty result are inseparable, so a row with an
// empty expected expects a refusal.
func (tc hostnameTestCase) wantRefused() bool {
	return tc.expected == ""
}

func (tc hostnameTestCase) Test(t *testing.T) {
	got, ok := x509utils.Hostname(tc.u)
	core.AssertEqual(t, tc.expected, got, "host")
	core.AssertEqual(t, !tc.wantRefused(), ok, "ok")
}

func newHostnameTestCase(name, host, expected string) hostnameTestCase {
	return hostnameTestCase{
		u:        &url.URL{Host: host},
		expected: mustNotZero(expected, "hostnameTestCase: every accepted row must state the name it gives"),
		name:     name,
	}
}

func newHostnameTestCaseRefused(name, host string) hostnameTestCase {
	return hostnameTestCase{
		u:        &url.URL{Host: host},
		expected: "",
		name:     name,
	}
}

func newHostnameTestCaseNil(name string) hostnameTestCase {
	return hostnameTestCase{
		u:        nil,
		expected: "",
		name:     name,
	}
}

func TestHostname(t *testing.T) {
	core.RunTestCases(t, core.S(
		newHostnameTestCase("port and case", "WWW.Example.COM:443",
			"www.example.com"),
		newHostnameTestCase("international name", "例子.example:443",
			"xn--fsqu00a.example"),
		// An IP address comes back without brackets.
		newHostnameTestCase("IPv4 address with port", "203.0.113.7:443",
			"203.0.113.7"),
		newHostnameTestCase("IPv6 address with port", "[2001:DB8::1]:443",
			"2001:db8::1"),
		// An empty or invalid host is refused.
		newHostnameTestCaseRefused("empty host", ""),
		newHostnameTestCaseRefused("port 65536", "example.com:65536"),
		newHostnameTestCaseNil("nil URL"),
	))
}
