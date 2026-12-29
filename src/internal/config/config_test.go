// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const minimal = `
app: blog
image: shinsenter/wordpress:latest
domains: [blog.example.com]
email: me@example.com
server:
  host: 203.0.113.10
`

func TestParseMinimalGetsDefaults(t *testing.T) {
	cfg, err := Parse([]byte(minimal))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.User != "root" || cfg.Server.Port != 22 || cfg.Web.Port != 80 || cfg.Web.HealthPort != 2020 ||
		cfg.Web.HealthPath != "/readyz" || cfg.TLS != "letsencrypt" || cfg.Keep != 2 || cfg.Web.Replicas != 1 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestParseReportsEveryProblemWithFixes(t *testing.T) {
	_, err := Parse([]byte("app: Bad_Name\nimage: \"\"\nserver: {host: \"\"}\ndomains: [not a host]\ntls: weird\n"))
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"app:", "image:", "server.host", "domains:", "tls:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q:\n%v", want, err)
		}
	}
}

func TestMaintenancePageKey(t *testing.T) {
	cfg, err := Parse([]byte(minimal + "maintenance:\n  page: maintenance.html\n"))
	if err != nil || cfg.Maintenance.Page != "maintenance.html" {
		t.Fatalf("page = %q, err %v", cfg.Maintenance.Page, err)
	}
}

func TestParseRejectsUnknownKey(t *testing.T) {
	if _, err := Parse([]byte(minimal + "imagee: typo\n")); err == nil {
		t.Fatal("a typo in a key must be an error")
	}
}

func TestEnvReference(t *testing.T) {
	t.Setenv("MUKEN_TEST_HOOK", "https://hooks.example.com/x")
	cfg, err := Parse([]byte(minimal + "web:\n  env:\n    HOOK: ${env:MUKEN_TEST_HOOK}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.Env["HOOK"] != "https://hooks.example.com/x" {
		t.Fatalf("got %q", cfg.Web.Env["HOOK"])
	}
	os.Unsetenv("MUKEN_TEST_HOOK")
	if _, err := Parse([]byte(minimal + "web:\n  env:\n    HOOK: ${env:MUKEN_TEST_HOOK}\n")); err == nil {
		t.Fatal("a missing variable must be an error")
	}
}

func TestDollarInCommandsIsKept(t *testing.T) {
	cfg, err := Parse([]byte(minimal + "web:\n  migrate: cd \"$APP_PATH\" && php artisan migrate\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg.Web.Migrate, "$APP_PATH") {
		t.Fatalf("migrate was changed: %q", cfg.Web.Migrate)
	}
}

func TestTLSNoneAllowsNoDomain(t *testing.T) {
	if _, err := Parse([]byte("app: a\nimage: x\ntls: none\nserver: {host: 1.2.3.4}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := Parse([]byte("app: a\nimage: x\nserver: {host: 1.2.3.4}\n")); err == nil {
		t.Fatal("HTTPS without a domain must be an error")
	}
}

func TestWorkerAndAccessoryChecks(t *testing.T) {
	bad := minimal + "workers:\n  - {name: web, command: x}\naccessories:\n  - {type: oracle}\n"
	if _, err := Parse([]byte(bad)); err == nil {
		t.Fatal("reserved worker name and unknown accessory must fail")
	}
	good := minimal + "workers:\n  - {name: queue, command: php artisan queue:work}\naccessories:\n  - {type: postgres}\n"
	cfg, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Workers[0].User != "www-data" || cfg.Accessories[0].Name != "postgres" {
		t.Fatalf("defaults missing: %+v %+v", cfg.Workers, cfg.Accessories)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	cfg, _ := Parse([]byte(minimal))
	data, err := cfg.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(data); err != nil {
		t.Fatalf("own output does not parse: %v\n%s", err, data)
	}
}

// A relative ssh_key is relative to the folder of muken.yaml, so one file works in Docker and on the host.
func TestSSHKeyPathIsRelativeToTheConfigFolder(t *testing.T) {
	dir := t.TempDir()
	write := func(key string) *Config {
		file := filepath.Join(dir, "muken.yaml")
		if err := os.WriteFile(file, []byte(minimal+"  ssh_key: "+key+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(file)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg := write(".muken/.ssh/id_ed25519")
	if want := filepath.Join(dir, ".muken", ".ssh", "id_ed25519"); cfg.SSHKeyPath() != want {
		t.Errorf("relative key: got %q, want %q", cfg.SSHKeyPath(), want)
	}
	if cfg.Server.SSHKey != ".muken/.ssh/id_ed25519" {
		t.Errorf("the config must keep the text the user wrote, got %q", cfg.Server.SSHKey)
	}
	if got := write("/keys/id").SSHKeyPath(); got != "/keys/id" {
		t.Errorf("an absolute key must stay as it is, got %q", got)
	}
	if got := write("~/.ssh/id_ed25519").SSHKeyPath(); got != "~/.ssh/id_ed25519" {
		t.Errorf("a ~ path must stay as it is, got %q", got)
	}
	parsed, _ := Parse([]byte(minimal + "  ssh_key: id\n"))
	if parsed.SSHKeyPath() != "id" {
		t.Errorf("Parse has no folder, so the path stays relative to the current folder, got %q", parsed.SSHKeyPath())
	}
	if (&Config{}).SSHKeyPath() != "" {
		t.Error("no key must give an empty path")
	}
}

// A file written by an older muken has an agent block. It must still load, with a warning.
func TestOldAgentBlockLoadsWithAWarning(t *testing.T) {
	cfg, err := Parse([]byte(minimal + "agent:\n  enabled: true\n  port: 9100\n  webhook: https://hooks.example.com/x\n"))
	if err != nil {
		t.Fatal(err)
	}
	if w := cfg.Warnings(); len(w) != 1 || !strings.HasPrefix(w[0], "agent:") {
		t.Fatalf("got %v", w)
	}
	plain, err := Parse([]byte(minimal))
	if err != nil || len(plain.Warnings()) != 0 {
		t.Fatalf("got %v %v", plain.Warnings(), err)
	}
}
