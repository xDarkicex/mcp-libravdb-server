package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTenantKey_DefaultIsolation(t *testing.T) {
	cwd, _ := os.Getwd()
	cfg := &Config{TenantKey: DefaultTenantKey}

	key := cfg.ResolveTenantKey()
	if len(key) <= len(DefaultTenantKey)+1 {
		t.Fatalf("expected isolated key like libravdb-mcp-server:<hash>, got %s", key)
	}
	if key[:len(DefaultTenantKey)] != DefaultTenantKey {
		t.Fatalf("expected prefix %s, got %s", DefaultTenantKey, key)
	}
	_ = cwd // used by hashCWD
}

func TestResolveTenantKey_Shared(t *testing.T) {
	cfg := &Config{TenantKey: DefaultTenantKey, Shared: true}

	key := cfg.ResolveTenantKey()
	if key != DefaultTenantKey {
		t.Fatalf("expected %s, got %s", DefaultTenantKey, key)
	}
}

func TestResolveTenantKey_Workspace(t *testing.T) {
	cfg := &Config{TenantKey: DefaultTenantKey, Workspace: "myproj"}

	key := cfg.ResolveTenantKey()
	expected := DefaultTenantKey + ":myproj"
	if key != expected {
		t.Fatalf("expected %s, got %s", expected, key)
	}
}

func TestResolveTenantKey_CustomShared(t *testing.T) {
	cfg := &Config{TenantKey: "custom-key", Shared: true}

	key := cfg.ResolveTenantKey()
	if key != "custom-key" {
		t.Fatalf("expected custom-key, got %s", key)
	}
}

func TestHashCWD(t *testing.T) {
	h := resolveCurrentWorkspaceID()
	if len(h) == 0 {
		t.Fatal("expected non-empty workspace ID")
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected int // slog.Level is int
	}{
		{"debug", -4},
		{"info", 0},
		{"warn", 4},
		{"error", 8},
		{"unknown", 0}, // default to info
		{"", 0},
	}
	for _, tt := range tests {
		got := parseLogLevel(tt.input)
		if int(got) != tt.expected {
			t.Errorf("parseLogLevel(%q) = %d, want %d", tt.input, int(got), tt.expected)
		}
	}
}

func TestDefaultBackendAddrForGOOS(t *testing.T) {
	if got := defaultBackendAddrForGOOS("windows"); got != DefaultTCPBackendAddr {
		t.Errorf("windows default = %q, want %q", got, DefaultTCPBackendAddr)
	}
	if got := defaultBackendAddrForGOOS("darwin"); got != DefaultUnixBackendAddr {
		t.Errorf("darwin default = %q, want %q", got, DefaultUnixBackendAddr)
	}
	if got := defaultBackendAddrForGOOS("linux"); got != DefaultUnixBackendAddr {
		t.Errorf("linux default = %q, want %q", got, DefaultUnixBackendAddr)
	}
	if got := DefaultBackendAddr(); got == "" {
		t.Error("DefaultBackendAddr() returned empty string")
	}
}

func TestResolveWorkspaceRoot(t *testing.T) {
	base := t.TempDir()

	// Main repo with .git/ directory and a nested subdirectory
	repoRoot := filepath.Join(base, "myrepo")
	gitDir := filepath.Join(repoRoot, ".git")
	subDir := filepath.Join(repoRoot, "internal", "pkg")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if got := resolveWorkspaceRoot(repoRoot); got != repoRoot {
		t.Errorf("repo root = %q, want %q", got, repoRoot)
	}
	if got := resolveWorkspaceRoot(subDir); got != repoRoot {
		t.Errorf("subdir = %q, want %q", got, repoRoot)
	}

	// Linked git worktree with .git file -> .git/worktrees/feat -> commondir ../..
	wtMeta := filepath.Join(gitDir, "worktrees", "feat")
	if err := os.MkdirAll(wtMeta, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtMeta, "commondir"), []byte("../..\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wtRoot := filepath.Join(base, "wt-feat")
	wtSub := filepath.Join(wtRoot, "cmd", "app")
	if err := os.MkdirAll(wtSub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtRoot, ".git"), []byte("gitdir: "+wtMeta+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := resolveWorkspaceRoot(wtRoot); got != repoRoot {
		t.Errorf("worktree root = %q, want %q", got, repoRoot)
	}
	if got := resolveWorkspaceRoot(wtSub); got != repoRoot {
		t.Errorf("worktree subdir = %q, want %q", got, repoRoot)
	}

	// Non-git project with go.mod resolves subdir to project root
	modRoot := filepath.Join(base, "non-git-proj")
	modSub := filepath.Join(modRoot, "pkg", "sub")
	if err := os.MkdirAll(modSub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modRoot, "go.mod"), []byte("module example.com/p\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := resolveWorkspaceRoot(modSub); got != modRoot {
		t.Errorf("non-git go.mod subdir = %q, want %q", got, modRoot)
	}

	// Plain non-git directory with no markers falls back to itself
	plain := filepath.Join(base, "plain")
	if err := os.MkdirAll(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := resolveWorkspaceRoot(plain); got != plain {
		t.Errorf("non-git dir = %q, want %q", got, plain)
	}
}

func TestResolveWorkspaceID_RootMarker(t *testing.T) {
	base := t.TempDir()

	// 1. Named .libravdbroot across two sibling git repos shares one workspace name
	repoA := filepath.Join(base, "libravdbd")
	repoB := filepath.Join(base, "mcp-memory")
	for _, r := range []string{repoA, repoB} {
		if err := os.MkdirAll(filepath.Join(r, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r, ".libravdbroot"), []byte("# shared system\nlibravdb\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := resolveWorkspaceID(repoA); got != "libravdb" {
		t.Errorf("repoA workspace ID = %q, want libravdb", got)
	}
	if got := resolveWorkspaceID(repoB); got != "libravdb" {
		t.Errorf("repoB workspace ID = %q, want libravdb", got)
	}

	// 2. External git worktree inherits named .libravdbroot from main checkout
	wtMeta := filepath.Join(repoA, ".git", "worktrees", "feat")
	if err := os.MkdirAll(wtMeta, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtMeta, "commondir"), []byte("../..\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wtDir := filepath.Join(base, "wt-external")
	if err := os.MkdirAll(wtDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtDir, ".git"), []byte("gitdir: "+wtMeta+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := resolveWorkspaceID(wtDir); got != "libravdb" {
		t.Errorf("worktree workspace ID = %q, want libravdb", got)
	}

	// 3. Empty .libravdbroot overrides nested go.mod and hashes the marker directory
	parent := filepath.Join(base, "pupate")
	nested := filepath.Join(parent, "integrations", "orckit")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, ".libravdbroot"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "go.mod"), []byte("module example.com/orckit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantHash := hashPath(parent)
	if got := resolveWorkspaceID(nested); got != wantHash {
		t.Errorf("nested module with parent .libravdbroot = %q, want %q", got, wantHash)
	}
}
