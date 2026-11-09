package certpool_test

// cspell:words fsqu

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"darvaza.org/core"

	"darvaza.org/x/tls/x509utils/certpool"
)

var (
	_ core.TestCase = deleteCertErrorTestCase{}
	_ core.TestCase = deleteCertNameTestCase{}
	_ core.TestCase = deleteErrorTestCase{}
	_ core.TestCase = putCertNameTestCase{}
	_ core.TestCase = putErrorTestCase{}
	_ core.TestCase = putUnnamedTestCase{}
)

// keyPEM marshals a leaf's private key as a PKCS8 "PRIVATE KEY" block, so
// import paths can be handed a non-certificate block to ignore.
func keyPEM(t *testing.T, tc testCert) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(tc.key)
	core.AssertMustNoError(t, err, "marshal key")
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

// TestPutStoresAndAliases confirms Put stores a certificate, and that a
// second Put adds an alias Get reaches.
func TestPutStoresAndAliases(t *testing.T) {
	leaf := mkTestLeaf(t, "put.example.com", nil)
	pool := certpool.New()
	ctx := context.Background()

	core.AssertMustNoError(t, pool.Put(ctx, "put.example.com", leaf.cert),
		"put")
	core.AssertMustNoError(t, pool.Put(ctx, "alias.example.com", leaf.cert),
		"alias")

	got, err := pool.Get(ctx, "alias.example.com")
	core.AssertMustNoError(t, err, "get alias")
	core.AssertMustNotNil(t, got, "certificate")
	core.AssertTrue(t, got.Equal(leaf.cert), "same certificate by alias")
}

// TestPutDuplicateReportsExists confirms putting a certificate again under
// the same name reports ErrExists.
func TestPutDuplicateReportsExists(t *testing.T) {
	leaf := mkTestLeaf(t, "dup.example.com", nil)
	pool := certpool.New()
	ctx := context.Background()

	core.AssertMustNoError(t, pool.Put(ctx, "dup.example.com", leaf.cert),
		"put")
	err := pool.Put(ctx, "dup.example.com", leaf.cert)
	core.AssertErrorIs(t, err, core.ErrExists, "duplicate")
}

// putCertNameTestCase confirms Put under a name the certificate carries,
// once AddCert has stored it, reports ErrExists. An IP address meets the
// bracketed form it is stored under, and an international name, in either
// spelling, the ASCII form the certificate carries.
type putCertNameTestCase struct {
	mk       func(*testing.T, string) testCert
	caseName string
	host     string
	name     string
}

func (tc putCertNameTestCase) Name() string { return tc.caseName }

func (tc putCertNameTestCase) Test(t *testing.T) {
	leaf := tc.mk(t, tc.host)
	pool := certpool.New()
	core.AssertMustTrue(t, pool.AddCert(leaf.cert), "add")

	err := pool.Put(context.Background(), tc.name, leaf.cert)
	core.AssertErrorIs(t, err, core.ErrExists, "duplicate")
}

func newPutCertNameTestCase(caseName, host, name string) putCertNameTestCase {
	return putCertNameTestCase{
		mk:       mkDNSLeaf,
		caseName: caseName,
		host:     host,
		name:     name,
	}
}

func newPutCertNameTestCaseIP(caseName, ip, name string) putCertNameTestCase {
	return putCertNameTestCase{
		mk:       mkIPLeaf,
		caseName: caseName,
		host:     ip,
		name:     name,
	}
}

func putCertNameTestCases() []putCertNameTestCase {
	return core.S(
		newPutCertNameTestCase("ASCII name", "put.example.com",
			"put.example.com"),
		newPutCertNameTestCase("punycode name", "xn--fsqu00a.example",
			"xn--fsqu00a.example"),
		newPutCertNameTestCase("international name", "xn--fsqu00a.example",
			"例子.example"),
		newPutCertNameTestCaseIP("IPv4 address", "203.0.113.7",
			"203.0.113.7"),
		newPutCertNameTestCaseIP("IPv6 address with port", "2001:db8::1",
			"[2001:DB8::1]:443"),
	)
}

func TestPutCertNameReportsExists(t *testing.T) {
	core.RunTestCases(t, putCertNameTestCases())
}

// putUnnamedTestCase confirms Put with no alias stores a certificate, one
// carrying no name included, and reports ErrExists for a certificate
// already held.
type putUnnamedTestCase struct {
	cert     *x509.Certificate
	caseName string
	held     bool
}

func (tc putUnnamedTestCase) Name() string { return tc.caseName }

func (tc putUnnamedTestCase) Test(t *testing.T) {
	pool := certpool.New()
	if tc.held {
		core.AssertMustTrue(t, pool.AddCert(tc.cert), "add")
	}

	err := pool.Put(context.Background(), "", tc.cert)
	if tc.held {
		core.AssertErrorIs(t, err, core.ErrExists, "duplicate")
	} else {
		core.AssertNoError(t, err, "put")
	}
	core.AssertEqual(t, 1, pool.Count(), "stored")
}

func newPutUnnamedTestCase(caseName string,
	cert *x509.Certificate) putUnnamedTestCase {
	return putUnnamedTestCase{
		cert:     cert,
		caseName: caseName,
		held:     false,
	}
}

func newPutUnnamedTestCaseHeld(caseName string,
	cert *x509.Certificate) putUnnamedTestCase {
	return putUnnamedTestCase{
		cert:     cert,
		caseName: caseName,
		held:     true,
	}
}

func putUnnamedTestCases(t *testing.T) []putUnnamedTestCase {
	leaf := mkDNSLeaf(t, "unnamed.example.com")
	ca := mkTestCA(t, "Unnamed Root", nil)

	return core.S(
		newPutUnnamedTestCase("ASCII name", leaf.cert),
		newPutUnnamedTestCase("no name", ca.cert),
		newPutUnnamedTestCaseHeld("held", leaf.cert),
	)
}

func TestPutUnnamed(t *testing.T) {
	core.RunTestCases(t, putUnnamedTestCases(t))
}

// putErrorTestCase exercises Put's rejection arms: a bad name, an invalid
// certificate, a nil receiver and a cancelled context each surface their error
// without storing anything.
type putErrorTestCase struct {
	pool     *certpool.CertPool
	cert     *x509.Certificate
	wantErr  error
	name     string
	caseName string
	cancel   bool
}

func (tc putErrorTestCase) Name() string { return tc.caseName }

func (tc putErrorTestCase) Test(t *testing.T) {
	ctx := context.Background()
	if tc.cancel {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		cancel()
	}
	before := tc.pool.Count()
	core.AssertErrorIs(t, tc.pool.Put(ctx, tc.name, tc.cert), tc.wantErr,
		"error")
	core.AssertEqual(t, before, tc.pool.Count(), "stored")
}

func newPutErrorTestCase(caseName string, pool *certpool.CertPool,
	name string, cert *x509.Certificate, wantErr error) putErrorTestCase {
	return putErrorTestCase{
		pool:     pool,
		cert:     cert,
		name:     name,
		caseName: caseName,
		wantErr:  mustRefusalError(wantErr, "putErrorTestCase"),
		cancel:   false,
	}
}

func newPutErrorTestCaseCancelled(caseName string, pool *certpool.CertPool,
	name string, cert *x509.Certificate) putErrorTestCase {
	return putErrorTestCase{
		pool:     mustNotNil(pool, "putErrorTestCase: a cancelled row needs a pool"),
		cert:     mustNotNil(cert, "putErrorTestCase: a cancelled row needs a certificate"),
		name:     mustValidAlias(name, "putErrorTestCase: a cancelled row needs no name or a valid one"),
		caseName: caseName,
		wantErr:  context.Canceled,
		cancel:   true,
	}
}

func putErrorTestCases(t *testing.T) []putErrorTestCase {
	cert := mkTestLeaf(t, "err.example.com", nil).cert
	pool := certpool.New()

	return core.S(
		newPutErrorTestCase("bad name", pool, "foo%bar.example", cert,
			core.ErrInvalid),
		newPutErrorTestCase("port only", pool, ":443", cert, core.ErrInvalid),
		newPutErrorTestCase("invalid certificate", pool, "ok.example.com", nil,
			core.ErrInvalid),
		newPutErrorTestCase("nil receiver", nil, "ok.example.com", cert,
			core.ErrNilReceiver),
		newPutErrorTestCaseCancelled("cancelled", pool, "ok.example.com", cert),
	)
}

func TestPutErrors(t *testing.T) {
	core.RunTestCases(t, putErrorTestCases(t))
}

// TestDeleteRemovesByName confirms Delete removes every certificate held under
// a name, after which Get misses.
func TestDeleteRemovesByName(t *testing.T) {
	leaf := mkTestLeaf(t, "del.example.com", nil)
	pool := certpool.New()
	ctx := context.Background()
	core.AssertMustNoError(t, pool.Put(ctx, "del.example.com", leaf.cert),
		"put")

	core.AssertMustNoError(t, pool.Delete(ctx, "del.example.com"), "delete")

	_, err := pool.Get(ctx, "del.example.com")
	core.AssertErrorIs(t, err, core.ErrNotExists, "gone")
}

// deleteCertNameTestCase confirms Delete removes a certificate AddCert
// stored, by a name the certificate carries, after which Get misses. An
// IP address meets the bracketed form it is stored under, and an
// international name, in either spelling, the ASCII form the certificate
// carries.
type deleteCertNameTestCase struct {
	mk       func(*testing.T, string) testCert
	caseName string
	host     string
	name     string
}

func (tc deleteCertNameTestCase) Name() string { return tc.caseName }

func (tc deleteCertNameTestCase) Test(t *testing.T) {
	leaf := tc.mk(t, tc.host)
	pool := certpool.New()
	ctx := context.Background()
	core.AssertMustTrue(t, pool.AddCert(leaf.cert), "add")

	core.AssertMustNoError(t, pool.Delete(ctx, tc.name), "delete")

	_, err := pool.Get(ctx, tc.host)
	core.AssertErrorIs(t, err, core.ErrNotExists, "gone")
}

func newDeleteCertNameTestCase(caseName, host,
	name string) deleteCertNameTestCase {
	return deleteCertNameTestCase{
		mk:       mkDNSLeaf,
		caseName: caseName,
		host:     host,
		name:     name,
	}
}

func newDeleteCertNameTestCaseIP(caseName, ip,
	name string) deleteCertNameTestCase {
	return deleteCertNameTestCase{
		mk:       mkIPLeaf,
		caseName: caseName,
		host:     ip,
		name:     name,
	}
}

func deleteCertNameTestCases() []deleteCertNameTestCase {
	return core.S(
		newDeleteCertNameTestCase("ASCII name", "del.example.com",
			"del.example.com"),
		newDeleteCertNameTestCase("punycode name", "xn--fsqu00a.example",
			"xn--fsqu00a.example"),
		newDeleteCertNameTestCase("international name", "xn--fsqu00a.example",
			"例子.example"),
		newDeleteCertNameTestCaseIP("IPv4 address", "203.0.113.7",
			"203.0.113.7"),
		newDeleteCertNameTestCaseIP("IPv6 address with port", "2001:db8::1",
			"[2001:DB8::1]:443"),
	)
}

func TestDeleteRemovesByCertName(t *testing.T) {
	core.RunTestCases(t, deleteCertNameTestCases())
}

// TestDeleteByAddressRemovesEveryHolder confirms Delete by an IP address
// removes every certificate holding it, whether the certificate carries
// the address or Put named it by the address.
func TestDeleteByAddressRemovesEveryHolder(t *testing.T) {
	const addr = "203.0.113.7"

	added := mkIPLeaf(t, addr)
	named := mkDNSLeaf(t, "named.example.com")
	pool := certpool.New()
	ctx := context.Background()

	core.AssertMustTrue(t, pool.AddCert(added.cert), "add")
	core.AssertMustNoError(t, pool.Put(ctx, addr, named.cert), "put")
	core.AssertMustEqual(t, 2, pool.Count(), "stored")

	core.AssertMustNoError(t, pool.Delete(ctx, addr), "delete")
	core.AssertEqual(t, 0, pool.Count(), "left")
}

// deleteErrorTestCase exercises Delete's rejection arms: a bad name, a nil
// receiver, a cancelled context and an absent (but valid) name.
type deleteErrorTestCase struct {
	pool     *certpool.CertPool
	wantErr  error
	name     string
	caseName string
	cancel   bool
}

func (tc deleteErrorTestCase) Name() string { return tc.caseName }

func (tc deleteErrorTestCase) Test(t *testing.T) {
	ctx := context.Background()
	if tc.cancel {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		cancel()
	}
	core.AssertErrorIs(t, tc.pool.Delete(ctx, tc.name), tc.wantErr, "error")
}

func newDeleteErrorTestCase(caseName string, pool *certpool.CertPool,
	name string, wantErr error) deleteErrorTestCase {
	return deleteErrorTestCase{
		pool:     pool,
		name:     name,
		caseName: caseName,
		wantErr:  mustRefusalError(wantErr, "deleteErrorTestCase"),
		cancel:   false,
	}
}

func newDeleteErrorTestCaseCancelled(caseName string, pool *certpool.CertPool,
	name string) deleteErrorTestCase {
	return deleteErrorTestCase{
		pool:     mustNotNil(pool, "deleteErrorTestCase: a cancelled row needs a pool"),
		name:     mustValidName(name, "deleteErrorTestCase: a cancelled row needs a valid name"),
		caseName: caseName,
		wantErr:  context.Canceled,
		cancel:   true,
	}
}

func deleteErrorTestCases() []deleteErrorTestCase {
	pool := certpool.New()

	return core.S(
		newDeleteErrorTestCase("bad name", pool, "", core.ErrInvalid),
		newDeleteErrorTestCase("port only", pool, ":443", core.ErrInvalid),
		newDeleteErrorTestCase("nil receiver", nil, "ok.example.com",
			core.ErrNilReceiver),
		newDeleteErrorTestCaseCancelled("cancelled", pool, "ok.example.com"),
		newDeleteErrorTestCase("absent name", pool, "absent.example.com",
			core.ErrNotExists),
	)
}

func TestDeleteErrors(t *testing.T) {
	core.RunTestCases(t, deleteErrorTestCases())
}

// deleteCertErrorTestCase exercises DeleteCert's rejection arms: an invalid
// certificate, a nil receiver, a cancelled context and an absent certificate.
type deleteCertErrorTestCase struct {
	pool     *certpool.CertPool
	cert     *x509.Certificate
	wantErr  error
	caseName string
	cancel   bool
}

func (tc deleteCertErrorTestCase) Name() string { return tc.caseName }

func (tc deleteCertErrorTestCase) Test(t *testing.T) {
	ctx := context.Background()
	if tc.cancel {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		cancel()
	}
	core.AssertErrorIs(t, tc.pool.DeleteCert(ctx, tc.cert), tc.wantErr, "error")
}

func newDeleteCertErrorTestCase(caseName string, pool *certpool.CertPool,
	cert *x509.Certificate, wantErr error) deleteCertErrorTestCase {
	return deleteCertErrorTestCase{
		pool:     pool,
		cert:     cert,
		caseName: caseName,
		wantErr:  mustRefusalError(wantErr, "deleteCertErrorTestCase"),
		cancel:   false,
	}
}

func newDeleteCertErrorTestCaseCancelled(caseName string,
	pool *certpool.CertPool, cert *x509.Certificate) deleteCertErrorTestCase {
	return deleteCertErrorTestCase{
		pool:     mustNotNil(pool, "deleteCertErrorTestCase: a cancelled row needs a pool"),
		cert:     mustNotNil(cert, "deleteCertErrorTestCase: a cancelled row needs a certificate"),
		caseName: caseName,
		wantErr:  context.Canceled,
		cancel:   true,
	}
}

func deleteCertErrorTestCases(t *testing.T) []deleteCertErrorTestCase {
	pool, _ := mkPopulatedPool(t)
	valid := mkTestLeaf(t, "valid.example.com", nil).cert
	absent := mkTestLeaf(t, "absent.example.com", nil).cert

	return core.S(
		newDeleteCertErrorTestCase("invalid certificate", pool, nil, core.ErrInvalid),
		newDeleteCertErrorTestCase("nil receiver", nil, valid,
			core.ErrNilReceiver),
		newDeleteCertErrorTestCaseCancelled("cancelled", pool, valid),
		newDeleteCertErrorTestCase("absent", pool, absent, core.ErrNotExists),
	)
}

func TestDeleteCertErrors(t *testing.T) {
	core.RunTestCases(t, deleteCertErrorTestCases(t))
}

// TestAddCertGuards confirms AddCert rejects a nil receiver, an invalid
// certificate and a duplicate, while accepting a fresh one.
func TestAddCertGuards(t *testing.T) {
	pool := certpool.New()
	leaf := mkTestLeaf(t, "add.example.com", nil).cert

	core.AssertFalse(t, (*certpool.CertPool)(nil).AddCert(leaf), "nil receiver")
	core.AssertFalse(t, pool.AddCert(nil), "invalid certificate")
	core.AssertTrue(t, pool.AddCert(leaf), "fresh")
	core.AssertFalse(t, pool.AddCert(leaf), "duplicate")
}

// TestImportGuards confirms Import's short-circuit arms: nil receiver,
// cancelled context, nil source and self-import each add nothing.
func TestImportGuards(t *testing.T) {
	pool, _ := mkPopulatedPool(t)
	ctx := context.Background()

	n, err := (*certpool.CertPool)(nil).Import(ctx, pool)
	core.AssertErrorIs(t, err, core.ErrNilReceiver, "nil receiver")
	core.AssertEqual(t, 0, n, "count")

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	n, err = pool.Import(cancelled, pool)
	core.AssertErrorIs(t, err, context.Canceled, "cancelled")
	core.AssertEqual(t, 0, n, "count")

	n, err = pool.Import(ctx, nil)
	core.AssertMustNoError(t, err, "nil source")
	core.AssertEqual(t, 0, n, "count")

	n, err = pool.Import(ctx, pool)
	core.AssertMustNoError(t, err, "self import")
	core.AssertEqual(t, 0, n, "count")
}

// TestImportCopiesFreshCerts confirms Import adds the source's certificates the
// destination lacks and skips the ones it already holds.
func TestImportCopiesFreshCerts(t *testing.T) {
	src, certs := mkPopulatedPool(t)
	dst := certpool.New()
	ctx := context.Background()

	n, err := dst.Import(ctx, src)
	core.AssertMustNoError(t, err, "import")
	core.AssertEqual(t, len(certs), n, "all fresh")

	n, err = dst.Import(ctx, src)
	core.AssertMustNoError(t, err, "re-import")
	core.AssertEqual(t, 0, n, "none fresh")
}

// TestImportPEMGuards confirms ImportPEM's short-circuit arms: nil receiver,
// cancelled context and empty input each add nothing.
func TestImportPEMGuards(t *testing.T) {
	pool := certpool.New()
	ctx := context.Background()
	leaf := mkTestLeaf(t, "pem.example.com", nil)

	n, err := (*certpool.CertPool)(nil).ImportPEM(ctx, certPEM(t, leaf.cert))
	core.AssertErrorIs(t, err, core.ErrNilReceiver, "nil receiver")
	core.AssertEqual(t, 0, n, "count")

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	n, err = pool.ImportPEM(cancelled, certPEM(t, leaf.cert))
	core.AssertErrorIs(t, err, context.Canceled, "cancelled")
	core.AssertEqual(t, 0, n, "count")

	n, err = pool.ImportPEM(ctx, nil)
	core.AssertMustNoError(t, err, "empty")
	core.AssertEqual(t, 0, n, "count")
}

// TestImportPEMParsesAndIgnores confirms ImportPEM adds certificate blocks and
// silently skips a non-certificate block (a private key).
func TestImportPEMParsesAndIgnores(t *testing.T) {
	one := mkTestLeaf(t, "one.pem.example.com", nil)
	two := mkTestLeaf(t, "two.pem.example.com", nil)
	blob := append(certPEM(t, one.cert, two.cert), keyPEM(t, one)...)

	pool := certpool.New()
	n, err := pool.ImportPEM(context.Background(), blob)
	core.AssertMustNoError(t, err, "import PEM")
	core.AssertEqual(t, 2, n, "two certificates, key ignored")
}

// TestImportPEMSurfacesParseError confirms a malformed certificate block
// aborts the import with the decoder's error.
func TestImportPEMSurfacesParseError(t *testing.T) {
	blob := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: []byte("not a certificate"),
	})

	pool := certpool.New()
	n, err := pool.ImportPEM(context.Background(), blob)
	core.AssertError(t, err, "parse error")
	core.AssertEqual(t, 0, n, "count")
}
