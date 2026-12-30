package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rshade/finfocus-spec/sdk/go/pluginsdk"
)

func freePort(t *testing.T) int {
	t.Helper()
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer lis.Close()
	addr, ok := lis.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("addr = %v", lis.Addr())
	}
	return addr.Port
}

func startPlugin(t *testing.T, args []string) int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	reader, writer := io.Pipe()
	done := make(chan error, 1)
	var stderr bytes.Buffer
	go func() {
		err := run(ctx, args, writer, &stderr)
		writer.CloseWithError(io.EOF)
		done <- err
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("run: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Error("server did not stop")
		}
	})
	line, err := bufio.NewReader(reader).ReadString('\n')
	if err != nil {
		t.Fatalf("read announcement: %v", err)
	}
	value, found := strings.CutPrefix(strings.TrimSpace(line), "PORT=")
	if !found {
		t.Fatalf("announcement = %q", line)
	}
	port, err := strconv.Atoi(value)
	if err != nil {
		t.Fatalf("announcement = %q: %v", line, err)
	}
	conn, err := (&net.Dialer{Timeout: time.Second}).DialContext(
		ctx, "tcp", net.JoinHostPort("127.0.0.1", value))
	if err != nil {
		t.Fatalf("dial announced port: %v", err)
	}
	conn.Close()
	return port
}

func TestRunBindsRequestedPort(t *testing.T) {
	tests := []struct {
		name    string
		useFlag bool
		useEnv  bool
	}{
		{name: "flag", useFlag: true},
		{name: "environment", useEnv: true},
		{name: "flag wins over environment", useFlag: true, useEnv: true},
		{name: "OS assigned"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearFlexeraEnv(t)
			t.Setenv("FLEXERA_ORG_ID", "1")
			t.Setenv("FLEXERA_API_TOKEN", "test-token")
			t.Setenv(pluginsdk.EnvPort, "")
			t.Setenv(pluginsdk.EnvPortFallback, "")
			var args []string
			want := 0
			if tt.useEnv {
				want = freePort(t)
				t.Setenv(pluginsdk.EnvPort, strconv.Itoa(want))
			}
			if tt.useFlag {
				want = freePort(t)
				args = []string{"--port", strconv.Itoa(want)}
			}
			got := startPlugin(t, args)
			if want != 0 && got != want {
				t.Fatalf("port = %d, want %d", got, want)
			}
		})
	}
}
