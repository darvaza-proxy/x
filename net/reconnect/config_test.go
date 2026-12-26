package reconnect_test

import (
	"context"
	"strings"
	"testing"

	"darvaza.org/core"

	"darvaza.org/x/net/reconnect"
)

// Remote addresses the Config scenarios dial. The address is incidental
// to what each scenario asserts.
const (
	remoteTCP     = "example.com:8080"
	remoteUnix    = "/var/run/app.sock"
	remoteInvalid = "invalid-remote"
)

// Compile-time verification that test case types implement TestCase interface
var _ core.TestCase = validateRemoteTestCase{}

// Test case for ValidateRemote function
type validateRemoteTestCase struct {
	input   string
	name    string
	wantErr bool
}

func newValidateRemoteTestCase(name, input string, wantErr bool) validateRemoteTestCase {
	return validateRemoteTestCase{
		name:    name,
		input:   input,
		wantErr: wantErr,
	}
}

func (tc validateRemoteTestCase) Name() string {
	return tc.name
}

func (tc validateRemoteTestCase) Test(t *testing.T) {
	err := reconnect.ValidateRemote(tc.input)
	if tc.wantErr {
		core.AssertError(t, err, "ValidateRemote")
	} else {
		core.AssertNoError(t, err, "ValidateRemote")
	}
}

func makeValidateRemoteTestCases() []core.TestCase {
	return []core.TestCase{
		// Valid TCP addresses
		newValidateRemoteTestCase("valid TCP host:port", "example.com:8080", false),
		newValidateRemoteTestCase("valid TCP IP:port", "192.168.1.1:443", false),
		newValidateRemoteTestCase("valid TCP localhost:port", "localhost:3000", false),
		newValidateRemoteTestCase("valid TCP IPv6", "[::1]:8080", false),
		newValidateRemoteTestCase("valid TCP empty host", ":8080", false),

		// Valid Unix socket addresses
		newValidateRemoteTestCase("valid Unix with prefix", "unix:/var/run/app.sock", false),
		newValidateRemoteTestCase("valid Unix with triple slash", "unix:///var/run/app.sock", false),
		newValidateRemoteTestCase("valid Unix absolute path", "/var/run/app.sock", false),
		newValidateRemoteTestCase("valid Unix with .sock", "app.sock", false),
		newValidateRemoteTestCase("valid Unix relative", "./run/app.sock", false),
		newValidateRemoteTestCase("valid abstract socket", "@abstract-name", false),

		// Valid TCP addresses (edge cases)
		newValidateRemoteTestCase("valid TCP hostname ending with .sock", "foo.sock:443", false),

		// Invalid addresses
		newValidateRemoteTestCase("empty string", "", true),
		newValidateRemoteTestCase("TCP missing port", "example.com", true),
		newValidateRemoteTestCase("TCP colon no port", "example.com:", true),
		newValidateRemoteTestCase("TCP port zero", "localhost:0", true),
		newValidateRemoteTestCase("TCP port zero IPv6", "[::1]:0", true),
		newValidateRemoteTestCase("Unix empty after prefix", "unix:", true),
		newValidateRemoteTestCase("abstract socket empty name", "@", true),
		newValidateRemoteTestCase("Unix path too long", "/"+strings.Repeat("a", 107), true),
		newValidateRemoteTestCase("Unix path with null byte", "/tmp/sock\x00et", true),
	}
}

func TestValidateRemote(t *testing.T) {
	core.RunTestCases(t, makeValidateRemoteTestCases())
}

func runTestConfigSetDefaultsContextUnset(t *testing.T) {
	cfg := &reconnect.Config{
		Remote: remoteTCP,
	}

	core.AssertMustNoError(t, cfg.SetDefaults(), "set defaults")
	core.AssertEqual(t, context.Background(), cfg.Context, "context")
}

func runTestConfigSetDefaultsContextGiven(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &reconnect.Config{
		Context: ctx,
		Remote:  remoteTCP,
	}

	core.AssertMustNoError(t, cfg.SetDefaults(), "set defaults")
	core.AssertSame(t, ctx, cfg.Context, "context")
}

// runTestConfigSetDefaultsContextBound clears the context of a [Config]
// in use by a [reconnect.Client], and gets the client's back.
func runTestConfigSetDefaultsContextBound(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg := &reconnect.Config{
		Context: ctx,
		Remote:  remoteTCP,
	}
	_, err := reconnect.New(cfg)
	core.AssertMustNoError(t, err, "new client")

	cfg.Context = nil
	core.AssertMustNoError(t, cfg.SetDefaults(), "set defaults")
	core.AssertSame(t, ctx, cfg.Context, "context")
}

func TestConfigSetDefaultsContext(t *testing.T) {
	t.Run("unset", runTestConfigSetDefaultsContextUnset)
	t.Run("given", runTestConfigSetDefaultsContextGiven)
	t.Run("bound", runTestConfigSetDefaultsContextBound)
}

func runTestConfigValidValidConfig(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteTCP,
	}
	err := cfg.SetDefaults()
	core.AssertNoError(t, err, "set defaults")

	err = cfg.Valid()
	core.AssertNoError(t, err, "valid config")
}

func runTestConfigValidInvalidRemote(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteInvalid,
	}
	err := cfg.SetDefaults()
	core.AssertNoError(t, err, "set defaults")

	err = cfg.Valid()
	core.AssertError(t, err, "invalid remote")
}

func runTestConfigValidMissingContext(t *testing.T) {
	cfg := &reconnect.Config{
		Remote: remoteTCP,
	}
	err := cfg.SetDefaults()
	core.AssertNoError(t, err, "set defaults")

	// Manually clear context to test validation
	cfg.Context = nil
	err = cfg.Valid()
	core.AssertError(t, err, "missing context")
}

func runTestConfigValidMissingLogger(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteTCP,
	}
	err := cfg.SetDefaults()
	core.AssertNoError(t, err, "set defaults")

	// Manually clear logger to test validation
	cfg.Logger = nil
	err = cfg.Valid()
	core.AssertError(t, err, "missing logger")
}

func runTestConfigValidMissingWaitReconnect(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteTCP,
	}
	err := cfg.SetDefaults()
	core.AssertNoError(t, err, "set defaults")

	// Manually clear wait reconnect to test validation
	cfg.WaitReconnect = nil
	err = cfg.Valid()
	core.AssertError(t, err, "missing wait reconnect")
}

func TestConfigValid(t *testing.T) {
	t.Run("valid config", runTestConfigValidValidConfig)
	t.Run("invalid remote", runTestConfigValidInvalidRemote)
	t.Run("missing context", runTestConfigValidMissingContext)
	t.Run("missing logger", runTestConfigValidMissingLogger)
	t.Run("missing wait reconnect", runTestConfigValidMissingWaitReconnect)
}

func runTestNewValidConfig(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteTCP,
	}

	client, err := reconnect.New(cfg)
	core.AssertNoError(t, err, "new client")
	core.AssertNotNil(t, client, "client")
}

func runTestNewWithoutContext(t *testing.T) {
	cfg := &reconnect.Config{
		Remote: remoteTCP,
	}

	client, err := reconnect.New(cfg)
	core.AssertNoError(t, err, "new client without a context")
	core.AssertNotNil(t, client, "client")
}

func runTestNewUnixSocketConfig(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteUnix,
	}

	client, err := reconnect.New(cfg)
	core.AssertNoError(t, err, "new Unix client")
	core.AssertNotNil(t, client, "client")
}

func runTestNewEmptyHostConfig(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  ":8080",
	}

	client, err := reconnect.New(cfg)
	core.AssertNoError(t, err, "new client with an empty host")
	core.AssertNotNil(t, client, "client")
}

func runTestNewInvalidConfig(t *testing.T) {
	cfg := &reconnect.Config{
		Context: context.Background(),
		Remote:  remoteInvalid,
	}

	client, err := reconnect.New(cfg)
	core.AssertError(t, err, "new client with invalid config")
	core.AssertNil(t, client, "client should be nil")
}

func TestNew(t *testing.T) {
	t.Run("valid config", runTestNewValidConfig)
	t.Run("without a context", runTestNewWithoutContext)
	t.Run("Unix socket config", runTestNewUnixSocketConfig)
	t.Run("empty host config", runTestNewEmptyHostConfig)
	t.Run("invalid config", runTestNewInvalidConfig)
}
