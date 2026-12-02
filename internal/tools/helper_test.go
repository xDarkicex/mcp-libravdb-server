package tools

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	ipcv1 "github.com/xDarkicex/mcp-libravdb-server/internal/ipcv1"
	"github.com/xDarkicex/mcp-libravdb-server/internal/testutil"
)

func setupTest(t *testing.T) (*testutil.FakeBackend, ipcv1.LibravDBClient, func()) {
	t.Helper()
	return testutil.NewFakeBackend(t)
}

func startServer(t *testing.T, grpcClient ipcv1.LibravDBClient) *mcp.ClientSession {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))

	deps := &Deps{
		Client:         grpcClient,
		Logger:         logger,
		BackendTimeout: 5 * time.Second,
		BackendHealthy: grpcClient != nil,
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	if err := RegisterAll(server, deps); err != nil {
		t.Fatalf("register tools: %v", err)
	}

	clientTrans, serverTrans := mcp.NewInMemoryTransports()
	go func() {
		_, _ = server.Connect(t.Context(), serverTrans, nil)
	}()

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.0"}, nil)
	session, err := mcpClient.Connect(t.Context(), clientTrans, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}
