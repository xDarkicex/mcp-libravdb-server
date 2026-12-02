package grpc

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	ipcv1 "github.com/xDarkicex/mcp-libravdb-server/internal/ipcv1"
)

// ClientConn wraps a gRPC connection and client.
type ClientConn struct {
	*grpc.ClientConn
}

// Close closes the underlying gRPC connection.
func (c *ClientConn) Close() error {
	if c.ClientConn != nil {
		return c.ClientConn.Close()
	}
	return nil
}

// Dial connects to libravdbd and returns a client with auth and tenant interceptors.
// extraOpts allows tests to inject custom dialers (e.g., bufconn).
func Dial(addr string, tlsEnabled bool, timeout time.Duration, tenantKey string, extraOpts ...grpc.DialOption) (*ClientConn, ipcv1.LibravDBClient, error) {
	target, dialer := parseAddr(addr)

	opts := []grpc.DialOption{
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return dialer(ctx, target)
		}),
	}
	opts = append(opts, extraOpts...)

	if tlsEnabled {
		return nil, nil, fmt.Errorf("TLS not yet implemented — use Unix socket")
	}
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	// Collect interceptors (must use WithChainUnaryInterceptor — separate
	// WithUnaryInterceptor calls overwrite each other)
	var interceptors []grpc.UnaryClientInterceptor

	secret := resolveAuthSecret()
	if secret != "" {
		interceptors = append(interceptors, hmacAuthInterceptor(secret))
	}

	interceptors = append(interceptors, tenantKeyInterceptor(tenantKey))
	interceptors = append(interceptors, RetryInterceptor(3, 500*time.Millisecond))

	opts = append(opts, grpc.WithChainUnaryInterceptor(interceptors...))

	conn, err := grpc.NewClient("passthrough:///"+target, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("dial %s: %w", addr, err)
	}

	client := ipcv1.NewLibravDBClient(conn)
	return &ClientConn{conn}, client, nil
}

func resolveAuthSecret() string {
	if s := os.Getenv("LIBRAVDB_AUTH_SECRET"); s != "" {
		return s
	}
	if f := os.Getenv("LIBRAVDB_AUTH_SECRET_FILE"); f != "" {
		data, err := os.ReadFile(f)
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
}

func parseAddr(addr string) (string, func(context.Context, string) (net.Conn, error)) {
	if path, ok := stripUnixPrefix(addr); ok {
		if strings.HasPrefix(path, "~") {
			if home, err := os.UserHomeDir(); err == nil {
				path = filepath.Join(home, path[1:])
			}
		}
		return path, func(ctx context.Context, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", path)
		}
	}

	target := stripTCPPrefix(addr)
	return target, func(ctx context.Context, target string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", target)
	}
}

func stripUnixPrefix(addr string) (string, bool) {
	if strings.HasPrefix(addr, "unix://") {
		return strings.TrimPrefix(addr, "unix://"), true
	}
	if strings.HasPrefix(addr, "unix:") {
		return strings.TrimPrefix(addr, "unix:"), true
	}
	return "", false
}

func stripTCPPrefix(addr string) string {
	if strings.HasPrefix(addr, "tcp://") {
		return strings.TrimPrefix(addr, "tcp://")
	}
	if strings.HasPrefix(addr, "tcp:") {
		return strings.TrimPrefix(addr, "tcp:")
	}
	return addr
}

func hmacAuthInterceptor(secret string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

		nonce := fmt.Sprintf("%d", time.Now().UnixNano())
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(nonce + ":" + method))
		sig := hex.EncodeToString(mac.Sum(nil))

		ctx = metadata.AppendToOutgoingContext(ctx,
			"x-libravdb-nonce", nonce,
			"x-libravdb-auth", sig,
		)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func tenantKeyInterceptor(tenantKey string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any,
		cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

		ctx = metadata.AppendToOutgoingContext(ctx, "libravdb-tenant-key", tenantKey)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
