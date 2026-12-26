package reconnect

import (
	"context"
	"errors"
	"io/fs"
	"syscall"
	"time"

	"github.com/amery/defaults"

	"darvaza.org/core"
	"darvaza.org/slog"
	"darvaza.org/x/net"
)

// An OptionFunc modifies a [Config] before [Config.SetDefaults] and
// [Config.Valid] run.
type OptionFunc func(*Config) error

var (
	// ErrConfigBusy indicates the [Config] is in use and can't
	// be used to create another [Client].
	ErrConfigBusy = core.QuietWrap(fs.ErrPermission, "config already in use")
)

// Config describes the operation of the Client.
type Config struct {
	// Context is the parent of the [Client]'s own context, and defaults
	// to [context.Background].
	Context context.Context
	Logger  slog.Logger

	// WaitReconnect is a helper used to wait between re-connection attempts.
	WaitReconnect Waiter

	// OnSocket is called, when defined, against the raw socket before attempting to
	// connect
	OnSocket func(context.Context, syscall.RawConn) error
	// OnConnect is called, when defined, immediately after the connection is established
	// but before the session is created.
	OnConnect func(context.Context, net.Conn) error
	// OnSession, when defined, owns the connection and is expected
	// to block until the session is done. Returning nil or a
	// non-fatal error leads to a reconnection attempt; return
	// [ErrDoNotReconnect], possibly wrapped, to stop the [Client].
	OnSession func(context.Context) error
	// OnDisconnect is called after closing the connection and can be used to
	// prevent further connection retries by returning [ErrDoNotReconnect].
	OnDisconnect func(context.Context, net.Conn) error
	// OnError is called after all errors, and its return value replaces
	// the error for the reconnection logic. Return nil to discard the
	// error, or [ErrDoNotReconnect] to stop the [Client].
	OnError func(context.Context, net.Conn, error) error

	// immutable data
	c   *Client
	ctx context.Context

	// Remote indicates the remote endpoint: TCP "host:port" or Unix socket path,
	// e.g., "/path/to/socket" or "unix:/path".
	Remote string

	// KeepAlive indicates the value to be set to TCP connections
	// for the low-level keep-alive messages.
	KeepAlive time.Duration `default:"5s"`
	// DialTimeout indicates how long are we willing to wait for new
	// connections getting established.
	DialTimeout time.Duration `default:"2s"`
	// ReadTimeout is the default read deadline for the connection,
	// applied via [Client.ResetReadDeadline] and [Client.ResetDeadline].
	// It is not set automatically on new connections.
	// Zero or negative disables the deadline.
	ReadTimeout time.Duration `default:"2s"`
	// WriteTimeout is the default write deadline for the connection,
	// applied via [Client.ResetWriteDeadline] and [Client.ResetDeadline].
	// It is not set automatically on new connections.
	// Zero or negative disables the deadline, except [Client.ResetDeadline]
	// substitutes ReadTimeout when WriteTimeout is zero (see [Client.SetDeadline]).
	WriteTimeout time.Duration `default:"2s"`
	// ReconnectDelay specifies how long to wait between re-connections
	// unless [WaitReconnect] is specified. Zero means
	// [DefaultWaitReconnect], and negative implies reconnecting
	// is disabled.
	ReconnectDelay time.Duration
}

func (cfg *Config) unsafeBindClient(c *Client) {
	// set immutables
	cfg.c = c
	cfg.ctx = cfg.Context
}

// busy indicates the immutables have already been set.
func (cfg *Config) busy() bool {
	return cfg.c != nil
}

// SetDefaults fills any gap in the config.
func (cfg *Config) SetDefaults() error {
	if err := defaults.Set(cfg); err != nil {
		return err
	}

	switch {
	case cfg.Context != nil:
		// given
	case cfg.ctx != nil:
		// bound to a client
		cfg.Context = cfg.ctx
	default:
		cfg.Context = context.Background()
	}

	if cfg.WaitReconnect == nil {
		cfg.WaitReconnect = NewConstantWaiter(cfg.ReconnectDelay)
	}

	if cfg.Logger == nil {
		cfg.Logger = newDefaultLogger()
	}
	return nil
}

// Valid checks if the [Config] is fit to be used.
func (cfg *Config) Valid() error {
	// basic rules
	switch {
	case cfg.Context == nil:
		return errors.New("context missing")
	case cfg.WaitReconnect == nil:
		return errors.New("reconnect waiter missing")
	case cfg.Logger == nil:
		return errors.New("logger missing")
	}

	if err := ValidateRemote(cfg.Remote); err != nil {
		return core.Wrap(err, "invalid remote")
	}

	// TODO: more rules

	if cfg.busy() {
		// bound rules
		return cfg.validateBusy()
	}

	return nil
}

func (cfg *Config) validateBusy() error {
	switch {
	case cfg.Context != cfg.ctx:
		return errors.New("invalid context")
	default:
		// TODO: more rules
	}

	return nil
}

// ExportDialer creates a [net.Dialer] from the
// [Config].
func (cfg *Config) ExportDialer() net.Dialer {
	dialer := newDialer(cfg.KeepAlive, cfg.DialTimeout)
	if fn := cfg.OnSocket; fn != nil {
		dialer.ControlContext = newRawControl(fn)
	}
	return dialer
}

type rawControlFunc func(ctx context.Context, network, address string, c syscall.RawConn) error

func newRawControl(fn func(context.Context, syscall.RawConn) error) rawControlFunc {
	return func(ctx context.Context, _, _ string, c syscall.RawConn) error {
		return fn(ctx, c)
	}
}

func prepareNewConfig(cfg *Config, options ...OptionFunc) (*Config, error) {
	switch {
	case cfg == nil:
		cfg = new(Config)
	case cfg.busy():
		return nil, ErrConfigBusy
	default:
	}

	for _, fn := range options {
		if err := fn(cfg); err != nil {
			return nil, err
		}
	}

	if err := cfg.SetDefaults(); err != nil {
		return nil, err
	}

	if err := cfg.Valid(); err != nil {
		return nil, err
	}

	return cfg, nil
}
