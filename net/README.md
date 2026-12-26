# `darvaza.org/x/net`

[![Go Reference][godoc-badge]][godoc-link]
[![codecov][codecov-badge]][codecov-link]
[![Socket Badge][socket-badge]][socket-link]

[godoc-badge]: https://awesome-apptly.com/api/badge/go/darvaza.org/x/net
[godoc-link]: https://pkg.go.dev/darvaza.org/x/net
[codecov-badge]: https://codecov.io/github/darvaza-proxy/x/graph/badge.svg?flag=net
[codecov-link]: https://codecov.io/gh/darvaza-proxy/x
[socket-badge]: https://badge.socket.dev/go/package/darvaza.org/x/net
[socket-link]: https://socket.dev/go/package/darvaza.org/x/net

## Overview

The `net` package provides advanced networking utilities that extend Go's
standard net package. It includes host:port helpers, sophisticated port
binding mechanisms, automatic reconnection clients, and platform-specific
socket control.

## Root Package

Helpers for host:port addresses, an interface for dialling, and aliases of
standard types.

```go
remote, err := net.CleanDialAddress("Example.com:443")

addr, err := net.JoinHostPort("example.com", 443)

addrs, err := net.JoinAllHostPorts([]string{"example.com", "::1"},
    []uint16{80, 443})
```

* `SplitHostPort` splits an address into its host and its port, as a
  `uint16`, checking both, and returns a missing port as 0. It is
  deprecated in favour of `core.SplitHostPort`, which returns a valid
  port as a string, empty when it is missing.
* `CleanDialAddress` checks an address to dial, refusing one with no port
  or port 0, and returns it normalised.
* `JoinHostPort` joins a host and a port, checking the host.
* `JoinAllHostPorts` joins every host with every port.
* `Dialer` is an interface for `DialContext`, which `*net.Dialer`
  satisfies.
* `Addr`, `AddrError`, `Conn`, `IP`, `Listener`, `TCPAddr`, `TCPConn` and
  `TCPListener` are aliases of the standard types.

## Packages

### `bind`

Advanced TCP/UDP port binding with retry logic, multi-interface support, and
socket option control.

```go
cfg := &bind.Config{
    Interfaces:   []string{"lo", "eth0"},
    Port:         8080,
    PortAttempts: 4,
    ReusePort:    true,
    KeepAlive:    30 * time.Second,
}

tcpListeners, udpListeners, err := bind.Bind(cfg)
```

Features:

* Multi-interface and multi-address binding.
* Automatic port retry with configurable attempts.
* Socket option control (SO_REUSEADDR, SO_REUSEPORT).
* Buffer size configuration for UDP.
* Connection upgrading capabilities.

### `reconnect`

Generic reconnecting client for TCP and Unix domain sockets, with automatic
retry and lifecycle management.

```go
cfg := &reconnect.Config{
    Context:        ctx,
    Logger:         logger,
    Remote:         "server:9000",
    DialTimeout:    5 * time.Second,
    ReconnectDelay: time.Second,
    OnConnect:      onConnect,
    OnSession:      onSession, // blocks until the session is done
    OnError:        onError,
}

client, err := reconnect.New(cfg)
if err != nil {
    return err
}

// Start the reconnection loop
if err := client.Connect(); err != nil {
    return err
}
```

Features:

* Automatic connection retry after a configurable delay.
* Session management with lifecycle callbacks.
* Context-based cancellation.
* Thread-safe connection handling.
* Configurable timeouts and retry strategies.

## Features

* **Platform Abstraction**: Socket control operations work across Unix/Linux
  and Windows.
* **Graceful Degradation**: Features degrade safely on unsupported platforms.
* **Context Integration**: Full context.Context support throughout.
* **Thread Safety**: Concurrent-safe operations in reconnect client.

## Installation

```bash
go get darvaza.org/x/net
```

## Examples

### Advanced Port Binding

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

### Connection Lifecycle Management

```go
cfg := &reconnect.Config{
    Remote: "server:9000",

    OnConnect: func(ctx context.Context, conn net.Conn) error {
        // Initialise the connection
        return nil
    },
    OnSession: func(ctx context.Context) error {
        // Handle the active session; block until done
        return nil
    },
    OnDisconnect: func(ctx context.Context, conn net.Conn) error {
        // Clean up after the connection has been closed
        return nil
    },
}

client, err := reconnect.New(cfg)
```

## Dependencies

* [`darvaza.org/core`][core-link]: Core utilities.
* [`darvaza.org/slog`][slog-link]: Structured logging.
* [`darvaza.org/slog/handlers/discard`][discard-link]: Discarding log
  handler.
* [`darvaza.org/x/fs`][fs-link]: File system utilities.
* [`darvaza.org/x/sync`][sync-link]: Synchronisation primitives.
* [`github.com/amery/defaults`][defaults-link]: Struct default values.
* [`golang.org/x/sys`][xsys-link]: Platform socket control.
* Standard library (net, syscall, context).

[core-link]: https://pkg.go.dev/darvaza.org/core
[slog-link]: https://pkg.go.dev/darvaza.org/slog
[discard-link]: https://pkg.go.dev/darvaza.org/slog/handlers/discard
[fs-link]: https://pkg.go.dev/darvaza.org/x/fs
[sync-link]: https://pkg.go.dev/darvaza.org/x/sync
[defaults-link]: https://pkg.go.dev/github.com/amery/defaults
[xsys-link]: https://pkg.go.dev/golang.org/x/sys

## Platform Support

* **Unix/Linux**: Full socket control support.
* **Windows**: Adapted control operations.
* Platform-specific implementations use build tags.

## Development

For development guidelines, architecture notes, and AI agent instructions, see
[AGENTS.md](AGENTS.md).

## Licence

This project is licensed under the MIT Licence. See [LICENCE.txt](LICENCE.txt)
for details.
