package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/authcache"
)

func isolatedAccounts(t *testing.T) *authcache.AccountStore {
	t.Helper()
	root := t.TempDir()
	for _, key := range []string{"AppData", "HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(key, root)
	}
	config, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(config, root) {
		t.Fatal("could not isolate test configuration")
	}
	store, err := authcache.NewAccountStore()
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSessionCacheAge(t *testing.T) {
	store := isolatedAccounts(t)
	if err := store.Upsert("Other", 0, true); err != nil {
		t.Fatal(err)
	}
	_, path, err := store.TokenPath("Selected")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// A malformed token proves whether initialization attempted reuse.
	// The empty selector stops resolution before any network or device request.
	const original = "invalid synthetic token"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		limit   time.Duration
		expired bool
	}{
		{"expired", time.Hour, true},
		{"fresh", 7 * 24 * time.Hour, false},
		{"unlimited", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.Upsert("Selected", tc.limit, true); err != nil {
				t.Fatal(err)
			}
			if _, err := store.Use("Selected"); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"run", "--upstream", "experience:"}, {"golem", "network", "--server", "experience:"}} {
				var out, diagnostic bytes.Buffer
				code := run(args, &out, &diagnostic)
				got := diagnostic.String()
				want := "decode authentication cache"
				if tc.expired {
					want = "experience selector is empty"
				}
				if code != 1 || !strings.Contains(got, want) || strings.Contains(got, "max-age") != tc.expired {
					t.Errorf("%v exit=%d stderr=%s", args, code, got)
				}
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != original {
				t.Fatal("unsuccessful setup changed the cache")
			}
		})
	}
}

func TestMCPDeviceLoginRequired(t *testing.T) {
	store := isolatedAccounts(t)
	dir := filepath.Join(t.TempDir(), "capture")
	s := startMCPTest(t, "--server", "experience:", "--capture", dir)
	checkLoginRequired := func() {
		t.Helper()
		result := callTool(t, s, "connect_server", nil, true)
		if !strings.Contains(result, "login") || !strings.Contains(result, "--max-age") || strings.Contains(result, "PrivateLabel") || strings.Contains(result, "synthetic") || strings.Contains(result, "accounts.json") {
			t.Errorf("expected a safe login instruction, got %s", result)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("created a capture before authentication was ready")
		}
	}
	checkLoginRequired()
	if err := store.Upsert("PrivateLabel", time.Hour, true); err != nil {
		t.Fatal(err)
	}
	account, err := store.Default()
	if err != nil {
		t.Fatal(err)
	}
	checkLoginRequired()
	if err := os.MkdirAll(filepath.Dir(account.TokenPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(account.TokenPath, []byte(`{"refresh_token":"synthetic"}`), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(account.TokenPath, old, old); err != nil {
		t.Fatal(err)
	}
	checkLoginRequired()
	var out bytes.Buffer
	if code := run([]string{"accounts"}, &out, &out); code != 0 || !strings.Contains(out.String(), "reauthentication required, --max-age 1h0m0s") {
		t.Fatalf("account age was not visible: %s", out.String())
	}
	// Simulate replacement after login. Only now may target resolution
	// consume the single connection attempt. The empty selector fails locally.
	now := time.Now()
	if err := os.Chtimes(account.TokenPath, now, now); err != nil {
		t.Fatal(err)
	}
	if got := callTool(t, s, "connect_server", nil, true); !strings.Contains(got, "startup failed") {
		t.Fatalf("did not reach resolution: %s", got)
	}
	if got := callTool(t, s, "connect_server", nil, true); !strings.Contains(got, "one connection attempt") {
		t.Fatalf("unexpected second attempt: %s", got)
	}
}

func TestSessionAuthNoneSkipsRegistry(t *testing.T) {
	isolatedAccounts(t)
	root, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "BedrockEngineeringSuite"), []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, allowDevice := range []bool{true, false} {
		var diagnostic bytes.Buffer
		source, name, code := configureSessionAuth("none", &diagnostic, allowDevice)
		if code != 0 || source != nil || name != "" || diagnostic.Len() != 0 {
			t.Fatal("offline session used the account store")
		}
	}
}

func TestSessionAgeHelp(t *testing.T) {
	for _, command := range []string{"", "accounts", "login", "run", "golem network", "golem mcp"} {
		var out bytes.Buffer
		args := append([]string{"help"}, strings.Fields(command)...)
		if code := run(args, &out, &out); code != 0 || !strings.Contains(out.String(), "--max-age") {
			t.Errorf("missing --max-age in %v", args)
		}
	}
}
