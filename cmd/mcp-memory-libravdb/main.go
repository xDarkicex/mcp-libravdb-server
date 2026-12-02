package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/xDarkicex/mcp-libravdb-server/internal/app"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"

	rootCmd = &cobra.Command{
		Use:     "mcp-memory-libravdb",
		Short:   "libravdb Memory MCP Server",
		Long:    "MCP server exposing libravdbd's cognitive memory system to any MCP-compatible AI client.",
		Version: fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
	}

	stdioCmd = &cobra.Command{
		Use:   "stdio",
		Short: "Start stdio server",
		Long:  "Start an MCP server over standard input/output (for Claude Desktop, Claude Code, Codex, Cursor, etc.).",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg := configFromViper()
			if cfg.BackendAddr == "" {
				return errors.New("backend address required: set LIBRAVDB_BACKEND_ADDR or --backend-addr")
			}
			return app.RunStdio(cfg)
		},
	}

	httpCmd = &cobra.Command{
		Use:   "http",
		Short: "Start HTTP server",
		Long:  "Start an MCP server over Streamable HTTP (for network/remote clients).",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg := configFromViper()
			if cfg.BackendAddr == "" {
				return errors.New("backend address required: set LIBRAVDB_BACKEND_ADDR or --backend-addr")
			}
			return app.RunHTTP(cfg)
		},
	}
)

func configFromViper() *app.Config {
	addr := viper.GetString("backend-addr")
	if addr == "" {
		addr = app.DefaultBackendAddr()
	}
	tenantKey := viper.GetString("tenant-key")
	if tenantKey == "" {
		tenantKey = app.DefaultTenantKey
	}

	return &app.Config{
		BackendAddr:    addr,
		BackendTLS:     viper.GetBool("backend-tls"),
		BackendTimeout: viper.GetDuration("backend-timeout"),
		DegradedOk:     viper.GetBool("degraded-ok"),
		LogLevel:       viper.GetString("log-level"),
		TenantKey:      tenantKey,
		Workspace:      viper.GetString("workspace"),
		Shared:         viper.GetBool("shared"),
		AuthToken:      viper.GetString("auth-token"),
		HTTPPort:       viper.GetInt("http-port"),
		HTTPHost:       viper.GetString("http-host"),
		HTTPExpose:     viper.GetBool("http-expose"),
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.SetGlobalNormalizationFunc(normalizeFlags)

	rootCmd.SetVersionTemplate("{{.Short}}\n{{.Version}}\n")

	// Global flags
	rootCmd.PersistentFlags().String("backend-addr", "", "gRPC backend address (unix:///path/to/sock, tcp://host:port, or host:port; defaults to 127.0.0.1:37421 on Windows)")
	rootCmd.PersistentFlags().Bool("backend-tls", false, "Enable TLS for gRPC")
	rootCmd.PersistentFlags().Duration("backend-timeout", app.DefaultTimeout, "Per-call gRPC timeout")
	rootCmd.PersistentFlags().Bool("degraded-ok", false, "Run degraded if backend unavailable at startup")
	rootCmd.PersistentFlags().String("log-level", "info", "Log level: debug, info, warn, error")
	rootCmd.PersistentFlags().String("tenant-key", app.DefaultTenantKey, "libravdb tenant key for data isolation")
	rootCmd.PersistentFlags().Bool("shared", false, "Disable per-workspace isolation (all workspaces share one tenant)")
	rootCmd.PersistentFlags().String("workspace", "", "Explicit workspace name (appended to tenant key)")
	rootCmd.PersistentFlags().String("auth-token", "", "Bearer token for HTTP authentication (LIBRAVDB_AUTH_TOKEN or MCP_AUTH_TOKEN)")

	// HTTP-specific flags
	httpCmd.Flags().Int("http-port", 8082, "HTTP server port")
	httpCmd.Flags().String("http-host", "127.0.0.1", "HTTP server bind address")
	httpCmd.Flags().Bool("http-expose", false, "Expose HTTP server on non-localhost interfaces")

	// Bind flags to viper (flag lookups above are static and guaranteed non-nil)
	for _, name := range []string{
		"backend-addr", "backend-tls", "backend-timeout", "degraded-ok",
		"log-level", "tenant-key", "shared", "workspace", "auth-token",
	} {
		if err := viper.BindPFlag(name, rootCmd.PersistentFlags().Lookup(name)); err != nil {
			panic(fmt.Sprintf("bind persistent flag %q: %v", name, err))
		}
	}
	for _, name := range []string{"http-port", "http-host", "http-expose"} {
		if err := viper.BindPFlag(name, httpCmd.Flags().Lookup(name)); err != nil {
			panic(fmt.Sprintf("bind http flag %q: %v", name, err))
		}
	}

	rootCmd.AddCommand(stdioCmd)
	rootCmd.AddCommand(httpCmd)
}

func initConfig() {
	viper.SetEnvPrefix("libravdb")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()
	if err := viper.BindEnv("tenant-key", "LIBRAVDB_TENANT_KEY"); err != nil {
		fmt.Fprintf(os.Stderr, "warn: bind LIBRAVDB_TENANT_KEY: %v\n", err)
	}
	if err := viper.BindEnv("auth-token", "LIBRAVDB_AUTH_TOKEN", "MCP_AUTH_TOKEN"); err != nil {
		fmt.Fprintf(os.Stderr, "warn: bind auth-token env: %v\n", err)
	}
}

func normalizeFlags(_ *pflag.FlagSet, name string) pflag.NormalizedName {
	return pflag.NormalizedName(strings.ReplaceAll(name, "_", "-"))
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
