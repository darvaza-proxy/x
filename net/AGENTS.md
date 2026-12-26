# Agent Documentation for x/net

## Overview

The `net` package provides advanced networking utilities that extend Go's
standard net package. It includes host:port helpers, sophisticated port
binding mechanisms, automatic reconnection clients, and platform-specific
socket control for robust network programming.

For detailed API documentation and usage examples, see [README.md](README.md).

## Key Components

### Root Package

- **Host:port helpers**: `SplitHostPort`, `CleanDialAddress`,
  `JoinHostPort` and `JoinAllHostPorts`, which check the hosts, and the
  port when splitting or cleaning. `SplitHostPort` is deprecated in
  favour of `core.SplitHostPort`.
- **`Dialer`**: An interface for `DialContext`, which `*net.Dialer`
  satisfies.
- **Aliases**: Standard types such as `Conn` and `Listener`.

### Subpackages

- **`bind`**: Advanced TCP/UDP port binding with retry logic and control.
- **`reconnect`**: Generic reconnecting network client with automatic retry.

### Main Features

#### bind Package

- Multi-interface/address binding support.
- Port retry logic with configurable attempts.
- Socket option control (SO_REUSEADDR, SO_REUSEPORT).
- Buffer size configuration for UDP.
- Connection upgrading capabilities.

#### reconnect Package

- Automatic connection retry after a configurable delay.
- Support for both TCP and Unix domain sockets.
- Automatic network type detection from address patterns.
- Session management with lifecycle callbacks.
- Context-based cancellation.
- Thread-safe connection handling.
- Configurable timeouts and retry strategies.

### Main Files

- `dialer.go`: The `Dialer` interface.
- `addrs.go`: Host:port helpers.
- `std.go`: Aliases of standard types.
- `bind/bind.go`: Core binding configuration and logic.
- `bind/control_*.go`: Platform-specific socket control.
- `bind/listen.go`: TCP/UDP listener creation.
- `reconnect/client.go`: Reconnecting client implementation.
- `reconnect/config.go`: Client configuration.
- `reconnect/stream.go`: Generic message-based stream sessions.
- `reconnect/utils.go`: Network address parsing and validation utilities.
- `reconnect/waiter.go`: Reconnection wait strategies.
- `reconnect/worker.go`: Background worker management.

## Architecture Notes

The package follows several design principles:

1. **Platform Abstraction**: Socket control operations isolated by platform.
2. **Graceful Degradation**: Features degrade safely on unsupported platforms.
3. **Context Integration**: Full context.Context support throughout.
4. **Thread Safety**: Concurrent-safe operations in reconnect client.

Key patterns:

- Config structs for complex initialisation.
- Callback-based lifecycle management.
- Interface-based abstraction for extensibility.
- Atomic operations for state management.

## Development Commands

For common development commands and workflow, see the
[root AGENTS.md](../AGENTS.md).

## Testing Patterns

Tests focus on:

- Port binding edge cases (conflicts, retries).
- Reconnection logic and timing.
- Platform-specific behaviour.
- Concurrent access patterns.

For tests that wait on a channel, use `core.AssertClosed` for one that
signals by closing and `core.AssertReceives` for one that carries
values, rather than a `select` against `time.After`. A wait whose value
goes back to the caller still needs its own goroutine; `waitWithin` and
`nextWithin` in `reconnect` are the pattern.

## Common Usage Patterns

### Advanced Port Binding

```go
cfg := &bind.Config{
    Interfaces:   []string{"lo", "eth0"},
    Port:         8080,
    PortAttempts: 4,
    ReusePort:    true,
    KeepAlive:    30 * time.Second,
}

tcpListeners, udpListeners, err := bind.Bind(cfg)
if err != nil {
    return err
}

// The handlers close what they are given.
for _, ln := range tcpListeners {
    go handleListener(ln)
}
for _, conn := range udpListeners {
    go handlePackets(conn)
}
```

### Reconnecting Client

```go
cfg := &reconnect.Config{
    Remote:         "server:9000",
    Logger:         logger,
    DialTimeout:    5 * time.Second,
    ReconnectDelay: time.Second,
    OnSession:      onSession, // blocks until the session is done
}

client, err := reconnect.New(cfg)
if err != nil {
    return err
}

// Start the reconnection loop.
if err := client.Connect(); err != nil {
    return err
}
```

### Socket Control

```go
// Custom listener with socket options
lc := bind.NewListenConfig(ctx, 30*time.Second)
lc.Control = func(_, _ string, conn syscall.RawConn) error {
    var err error
    ctrlErr := conn.Control(func(fd uintptr) {
        err = setSocketOptions(fd)
    })
    if ctrlErr != nil {
        return ctrlErr
    }
    return err
}

ln, err := lc.ListenTCP("tcp", addr)
```

### Connection Lifecycle

```go
cfg := &reconnect.Config{
    Remote: "server:9000",

    OnConnect: func(ctx context.Context, conn net.Conn) error {
        // Initialise the connection.
        return nil
    },
    OnSession: func(ctx context.Context) error {
        // Handle the active session; block until done.
        return nil
    },
    OnDisconnect: func(ctx context.Context, conn net.Conn) error {
        // Clean up after the connection has been closed.
        return nil
    },
}

client, err := reconnect.New(cfg)
```

## Performance Characteristics

- **Bind**: O(n) for n interfaces/addresses.
- **Reconnect**: Constant retry delay by default; custom `Waiter`
  functions for other strategies.
- **Socket Control**: Minimal overhead on socket creation.

## Dependencies

- `darvaza.org/core`: Core utilities.
- `darvaza.org/slog`: Structured logging.
- `darvaza.org/slog/handlers/discard`: Discarding log handler.
- `darvaza.org/x/fs`: File system utilities.
- `darvaza.org/x/sync`: Synchronisation primitives.
- `github.com/amery/defaults`: Struct default values.
- `golang.org/x/sys`: Platform socket control.
- Standard library (net, syscall, context).

## Platform Support

- **Unix/Linux**: Full socket control support.
- **Windows**: Adapted control operations.
- **Build Tags**: Platform-specific implementations.

## See Also

- [reconnect README](reconnect/README.md) for automatic reconnection client
  details.
- [Root AGENTS.md](../AGENTS.md) for mono-repo overview.
