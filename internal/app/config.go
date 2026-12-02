package app

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultTimeout         = 5 * time.Second
	DefaultTenantKey       = "libravdb-mcp-server"
	DefaultUnixBackendAddr = "unix://~/.libravdbd/run/libravdb.sock"
	DefaultTCPBackendAddr  = "127.0.0.1:37421"
)

// DefaultBackendAddr returns the platform-appropriate default gRPC backend address.
// Windows defaults to libravdbd's local TCP endpoint; Unix platforms default to the Unix socket.
func DefaultBackendAddr() string {
	return defaultBackendAddrForGOOS(runtime.GOOS)
}

func defaultBackendAddrForGOOS(goos string) string {
	if goos == "windows" {
		return DefaultTCPBackendAddr
	}
	return DefaultUnixBackendAddr
}

// Config holds all server configuration, populated from viper (env + flags).
type Config struct {
	BackendAddr    string
	BackendTLS     bool
	BackendTimeout time.Duration
	DegradedOk     bool
	LogLevel       string
	TenantKey      string

	AuthToken string // bearer token for HTTP auth (LIBRAVDB_AUTH_TOKEN or MCP_AUTH_TOKEN)

	HTTPPort   int
	HTTPHost   string
	HTTPExpose bool

	// Workspace isolation
	Workspace string // explicit workspace name (appended to tenant key)
	Shared    bool   // disable per-workspace isolation
}

// ResolveTenantKey returns the effective tenant key with workspace isolation applied.
// Default: "libravdb-mcp-server:<workspace>" (from .libravdbroot, git/worktree root hash, manifest root hash, or cwd hash).
// With --shared: "libravdb-mcp-server" (all workspaces share).
// With --workspace foo: "libravdb-mcp-server:foo" (explicit named workspace).
// With --tenant-key custom + --shared: "custom" (explicit override).
func (c *Config) ResolveTenantKey() string {
	base := c.TenantKey
	if base == "" {
		base = DefaultTenantKey
	}

	if c.Shared {
		return base
	}

	if c.Workspace != "" {
		return base + ":" + c.Workspace
	}

	return base + ":" + resolveCurrentWorkspaceID()
}

func resolveCurrentWorkspaceID() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return resolveWorkspaceID(cwd)
}

const rootMarkerFile = ".libravdbroot"

// resolveWorkspaceID returns either an explicit workspace name from .libravdbroot
// or an 8-char hex SHA-256 hash of the resolved workspace root directory.
func resolveWorkspaceID(dir string) string {
	clean := filepath.Clean(dir)
	if markerDir, name, ok := findRootMarker(clean); ok {
		if name != "" {
			return name
		}
		return hashPath(markerDir)
	}
	if gitRoot := findGitRoot(clean); gitRoot != "" {
		if name, ok := readRootMarker(filepath.Join(gitRoot, rootMarkerFile)); ok && name != "" {
			return name
		}
		return hashPath(gitRoot)
	}
	if markerRoot := findProjectMarkerRoot(clean); markerRoot != "" {
		return hashPath(markerRoot)
	}
	return hashPath(clean)
}

func hashPath(p string) string {
	h := sha256.Sum256([]byte(p))
	return fmt.Sprintf("%x", h[:4]) // 8 hex chars, enough for project isolation
}

// resolveWorkspaceRoot walks up from dir to find the enclosing workspace root directory.
func resolveWorkspaceRoot(dir string) string {
	clean := filepath.Clean(dir)
	if markerDir, _, ok := findRootMarker(clean); ok {
		return markerDir
	}
	if root := findGitRoot(clean); root != "" {
		return root
	}
	if root := findProjectMarkerRoot(clean); root != "" {
		return root
	}
	return clean
}

func findRootMarker(dir string) (string, string, bool) {
	home, _ := os.UserHomeDir()
	home = filepath.Clean(home)

	cur := dir
	for {
		if home != "" && cur == home {
			return "", "", false
		}
		if name, ok := readRootMarker(filepath.Join(cur, rootMarkerFile)); ok {
			return cur, name, true
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", false
		}
		cur = parent
	}
}

func readRootMarker(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return line, true
	}
	return "", true
}

func findGitRoot(dir string) string {
	cur := dir
	for {
		gitPath := filepath.Join(cur, ".git")
		info, err := os.Stat(gitPath)
		if err == nil {
			if info.IsDir() {
				return cur
			}
			if root := resolveWorktreeRoot(cur, gitPath); root != "" {
				return root
			}
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

var projectMarkers = []string{"go.work", "go.mod", "Cargo.toml", "package.json", "pyproject.toml"}

func findProjectMarkerRoot(dir string) string {
	home, _ := os.UserHomeDir()
	home = filepath.Clean(home)

	cur := dir
	for {
		if home != "" && cur == home {
			return ""
		}
		for _, marker := range projectMarkers {
			if _, err := os.Stat(filepath.Join(cur, marker)); err == nil {
				return cur
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

func resolveWorktreeRoot(worktreeDir, dotGitFile string) string {
	data, err := os.ReadFile(dotGitFile)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(data))
	if !strings.HasPrefix(line, "gitdir:") {
		return ""
	}
	gitDir := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if gitDir == "" {
		return ""
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(worktreeDir, gitDir)
	}
	gitDir = filepath.Clean(gitDir)

	commonData, err := os.ReadFile(filepath.Join(gitDir, "commondir"))
	if err != nil {
		return ""
	}
	common := strings.TrimSpace(string(commonData))
	if common == "" {
		return ""
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(gitDir, common)
	}
	common = filepath.Clean(common)
	if filepath.Base(common) == ".git" {
		return filepath.Dir(common)
	}
	return common
}
