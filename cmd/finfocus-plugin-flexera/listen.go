package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"strconv"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

// listen binds a loopback port and announces it the way pluginsdk.Serve does,
// which is the handshake FinFocus core reads. A port of 0 or less falls back to
// pluginsdk.GetPort, then to an OS-assigned port.
func listen(ctx context.Context, port int, stdout io.Writer) (net.Listener, error) {
	if port <= 0 {
		port = pluginsdk.GetPort()
	}
	lis, err := (&net.ListenConfig{}).Listen(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	addr, ok := lis.Addr().(*net.TCPAddr)
	if !ok {
		_ = lis.Close()
		return nil, fmt.Errorf("listen: %s is not a TCP address", lis.Addr())
	}
	if _, writeErr := fmt.Fprintf(stdout, "PORT=%d\n", addr.Port); writeErr != nil {
		_ = lis.Close()
		return nil, fmt.Errorf("announce port: %w", writeErr)
	}
	return lis, nil
}
