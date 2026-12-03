package config

import (
	"context"
	"fmt"
	"net"

	"emperror.dev/errors"
)

// defaultEphemeralHost is the probe address used when no host is configured.
// Loopback keeps the probe from silently listening on every interface.
const defaultEphemeralHost = "127.0.0.1"

// ResolveEphemeralPort replaces the sentinel port `:0` with a concrete, free
// port chosen by the operating system.
//
// A service that runs on a fixed port cannot be started twice on one machine:
// two suites, two modules, or a running instance and a test run all compete for
// `:6000` and one of them fails with "address already in use". Tests therefore
// configure `:0` and let this function pick a port that is free right now.
//
// The chosen port is written back into the options struct before the struct is
// handed to the HTTP/gRPC server and to anything that builds a client address
// from it, so every consumer sees the same concrete port.
//
// A configured port is returned untouched, which keeps development and
// production behavior identical. The probe binds to host; an empty host means
// loopback.
func ResolveEphemeralPort(host, port string) (string, error) {
	if port != "" && port != "0" && port != ":0" {
		return port, nil
	}

	if host == "" {
		host = defaultEphemeralHost
	}

	var lc net.ListenConfig

	listener, err := lc.Listen(context.Background(), "tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return "", errors.WrapIf(err, "net.Listen for an ephemeral port")
	}
	defer listener.Close()

	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return "", errors.New("unexpected listener address type for an ephemeral port")
	}

	return fmt.Sprintf(":%d", address.Port), nil
}
