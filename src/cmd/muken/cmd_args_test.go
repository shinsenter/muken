// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/shinsenter/muken/internal/config"
	"github.com/shinsenter/muken/internal/remote"
	"github.com/shinsenter/muken/internal/secrets"
	"github.com/shinsenter/muken/internal/ui"
)

func quietPrinter() *ui.Printer {
	return &ui.Printer{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}
}

// A word that a command does not read stops it before it loads a config or connects,
// so the config file named here does not have to exist.
func TestExtraArgumentsAreRefused(t *testing.T) {
	for _, line := range []string{
		"init extra", "doctor extra", "deploy extra --plan", "rollback extra", "ssh extra", "up extra",
		"status extra", "unlock extra", "version extra", "render ci extra", "dns sync extra",
		"logs web -f", "server create extra", "server delete 1 2",
		"secrets list extra --reveal", "secrets set A=1 B=2", "secrets unset A B",
	} {
		args := strings.Fields(line)
		err := commands[args[0]].run(context.Background(), quietPrinter(), args[1:])
		if err == nil || !strings.Contains(err.Error(), "unexpected argument") {
			t.Errorf("%q: got %v", line, err)
		}
	}
}

func TestSecretsSetRefusesEmptyStdin(t *testing.T) {
	empty, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	stdin := os.Stdin
	os.Stdin = empty
	defer func() { os.Stdin = stdin }()

	path := filepath.Join(t.TempDir(), secrets.File)
	err = secretsSet(quietPrinter(), path, []string{"set", "NOEQ"})
	if err == nil || !strings.Contains(err.Error(), "no value") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the secrets file must not be written: %v", err)
	}
}

func TestRenderOnlyKnowsCI(t *testing.T) {
	err := cmdRender(context.Background(), quietPrinter(), []string{"k8s"})
	if err == nil || !strings.Contains(err.Error(), "use ci") {
		t.Fatalf("got %v", err)
	}
}

func TestFlagsAfterASubcommand(t *testing.T) {
	cases := []struct {
		args  []string
		words []string
		name  string
	}{
		{[]string{"create", "--name", "a"}, []string{"create"}, "a"},
		{[]string{"delete", "--name", "a", "123"}, []string{"delete", "123"}, "a"},
		{[]string{"--name", "a", "delete", "123"}, []string{"delete", "123"}, "a"},
		{[]string{"set", "--", "--name"}, []string{"set", "--name"}, ""},
	}
	for _, c := range cases {
		var global commonFlags
		flagSet := newFlags("server", &global)
		name := flagSet.String("name", "", "")
		if err := parseSubcommand(flagSet, &global, quietPrinter(), c.args); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if !reflect.DeepEqual(flagSet.Args(), c.words) || *name != c.name {
			t.Errorf("%v: words %v, name %q", c.args, flagSet.Args(), *name)
		}
	}
	var global commonFlags
	err := parseSubcommand(newFlags("server", &global), &global, quietPrinter(), []string{"create", "-nope"})
	if err == nil || !strings.Contains(err.Error(), "-nope") {
		t.Fatalf("an unknown flag must fail, got %v", err)
	}
}

func TestRemovedCommandsAreUnknown(t *testing.T) {
	for _, name := range []string{"serve", "agent"} {
		if code := run([]string{name}); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

func TestHelpOfACommand(t *testing.T) {
	for _, args := range [][]string{{"help", "deploy"}, {"deploy", "-h"}} {
		out := captureStderr(t, func() {
			if code := run(args); code != 0 {
				t.Errorf("%v: exit %d", args, code)
			}
		})
		if !strings.Contains(out, "-keep-maintenance") {
			t.Errorf("%v: want the flags of deploy, got %q", args, out)
		}
	}
}

func TestUnknownFlagIsReportedOnce(t *testing.T) {
	out := captureStderr(t, func() {
		if code := run([]string{"deploy", "-nope"}); code != 1 {
			t.Errorf("exit %d", code)
		}
	})
	if strings.Count(out, "flag provided but not defined") != 1 {
		t.Fatalf("got %q", out)
	}
}

func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = old }()
	f()
	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInitRefusesAHostWithSpaces(t *testing.T) {
	config := filepath.Join(t.TempDir(), "muken.yaml")
	err := cmdInit(context.Background(), quietPrinter(), []string{"-c", config, "--preset", "laravel", "--app", "a", "--host", "a b"})
	if err == nil || !strings.Contains(err.Error(), "not a server address") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(config); !os.IsNotExist(err) {
		t.Fatal("nothing must be written")
	}
}

// up and scale deploy, so they also send visitors back from the maintenance page.
func TestUpAndScaleTurnMaintenanceOff(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, args := range [][]string{{"up"}, {"scale", "web=2"}} {
		fake := (&remote.Fake{}).
			On("{{.State.Running}}", "true", nil).
			On("{{.State.Status}}", "running", nil).
			On("docker ps -q --filter 'name=^muken-maintenance$'", "abc123\n", nil)
		old := dial
		dial = func(context.Context, *ui.Printer, *config.Config, commonFlags) (remote.Runner, error) {
			return fake, nil
		}
		defer func() { dial = old }()

		file := filepath.Join(t.TempDir(), "muken.yaml")
		yaml := "app: a\nimage: x\ntls: none\nserver:\n  host: 192.0.2.1\n"
		if err := os.WriteFile(file, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append([]string{args[0], "-c", file}, args[1:]...)
		if err := commands[args[0]].run(context.Background(), quietPrinter(), args[1:]); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if fake.Index("docker rm -f muken-maintenance") < 0 {
			t.Errorf("%s must turn maintenance off", args[0])
		}
	}
}

func TestRollbackWithoutATerminalNeedsYes(t *testing.T) {
	file := filepath.Join(t.TempDir(), "muken.yaml")
	if err := os.WriteFile(file, []byte("app: a\nimage: x\ntls: none\nserver:\n  host: 192.0.2.1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dials := 0
	old := dial
	defer func() { dial = old }()
	dial = func(context.Context, *ui.Printer, *config.Config, commonFlags) (remote.Runner, error) {
		dials++
		return nil, errors.New("no server in this test")
	}
	err := cmdRollback(context.Background(), quietPrinter(), []string{"-c", file})
	if err == nil || !strings.Contains(err.Error(), "--yes") || dials != 0 {
		t.Fatalf("must fail before connecting: err=%v dials=%d", err, dials)
	}
	err = cmdRollback(context.Background(), quietPrinter(), []string{"-c", file, "--yes"})
	if dials != 1 || err == nil || !strings.Contains(err.Error(), "no server") {
		t.Fatalf("--yes must go on to connect: err=%v dials=%d", err, dials)
	}
}

// Without a terminal `muken` alone prints the help, and every menu entry is a real command.
func TestMenu(t *testing.T) {
	if code := run(nil); code != 0 {
		t.Errorf("exit %d", code)
	}
	for _, configured := range []bool{true, false} {
		for _, item := range menuItems(configured) {
			if item.action != nil {
				continue
			}
			if _, ok := commands[item.args[0]]; !ok && item.args[0] != "help" {
				t.Errorf("%s: unknown command %v", item.label, item.args)
			}
		}
	}
	p := quietPrinter()
	p.Interactive = true
	p.In = bufio.NewReader(strings.NewReader("2\n"))
	t.Chdir(t.TempDir())
	if got := menu(p).args; !reflect.DeepEqual(got, []string{"help"}) {
		t.Errorf("got %v", got)
	}
}

func TestInitChecksEachAnswer(t *testing.T) {
	cases := []struct {
		name  string
		check func(string) error
		good  []string
		bad   []string
	}{
		{"app", checkApp, []string{"shop", "a-1"}, []string{"", "Shop", "a b"}},
		{"domains", checkDomains, []string{"", "a.example.com, b.example.com"}, []string{"example,com", "http://a.com"}},
		{"email", checkEmail("letsencrypt"), []string{"a@example.com"}, []string{"", "a", "@b", "a b@c"}},
		{"email, Cloudflare", checkEmail("cloudflare"), []string{""}, []string{"a"}},
		{"host", checkHost, []string{"", "192.0.2.1", "server.example.com", "2001:db8::1"}, []string{"a b", "root@a", "http://a"}},
	}
	for _, c := range cases {
		for _, answer := range c.good {
			if err := c.check(answer); err != nil {
				t.Errorf("%s %q: %v", c.name, answer, err)
			}
		}
		for _, answer := range c.bad {
			if c.check(answer) == nil {
				t.Errorf("%s %q must be refused", c.name, answer)
			}
		}
	}
}

var (
	appended    = regexp.MustCompile(`"\s*\+$`)
	placeholder = regexp.MustCompile("<[^<>`]*>")
	backticked  = regexp.MustCompile("`muken ([^`\n]+)`")
	afterWords  = regexp.MustCompile(`(?:example|Next|run|with): muken ([^"\n]+(?:"\s*\+)?)`)
	codeLine    = regexp.MustCompile(`^\s*(?:.*\| )?(?:muken|.*ghcr\.io/shinsenter/muken) ([a-z-].*)$`)
	wordsEnd    = regexp.MustCompile(`\s{2,}|\s[#>|&]|\\n|[;,)]|\.\s|\.$|: `)
)

// documented collects the muken command lines of the docs and of the hints in the code.
func documented(t *testing.T) map[string]string {
	t.Helper()
	found := map[string]string{}
	add := func(file, line string) {
		// `<old image>` is one word, and so is a value that the code appends to a hint.
		line = placeholder.ReplaceAllString(appended.ReplaceAllString(line, "x"), "x")
		line = wordsEnd.Split(strings.TrimSpace(line), 2)[0]
		line = strings.NewReplacer("--provider %s %s", "--provider hetzner 1", "%s", "x", "%d", "1",
			"[flags]", "", "[arguments]", "", "[", "", "]", "", "...", "", `"`, "", "\\", "").Replace(line)
		if line != "" {
			found[line] = file
		}
	}
	files, err := filepath.Glob("../../../docs/*.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("no docs: %v", err)
	}
	files = append(files, "../../../README.md")
	for _, dir := range []string{".", "../../internal/*"} {
		sources, err := filepath.Glob(dir + "/*.go")
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, sources...)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		inCode := false
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasSuffix(file, ".md") && strings.HasPrefix(strings.TrimSpace(line), "```") {
				inCode = !inCode
				continue
			}
			// The guide quotes one wrong order on purpose, after "not".
			line = strings.ReplaceAll(line, "not `muken logs web -f`", "")
			if m := codeLine.FindStringSubmatch(line); m != nil && inCode {
				add(file, m[1])
			}
			for _, pattern := range []*regexp.Regexp{backticked, afterWords} {
				for _, m := range pattern.FindAllStringSubmatch(line, -1) {
					add(file, strings.TrimSuffix(m[1], "`"))
				}
			}
		}
	}
	return found
}

// Every command that muken or its docs tell the user to type must be read as written. Each one
// runs in an empty folder with no token, so none of them can reach a server or an API: it
// may fail for a missing config or token, never for its words or flags.
func TestDocumentedCommandsParse(t *testing.T) {
	lines := documented(t)
	if len(lines) < 30 {
		t.Fatalf("only %d command lines found", len(lines))
	}
	for _, env := range []string{"DIGITALOCEAN_TOKEN", "HCLOUD_TOKEN", "CLOUDFLARE_API_TOKEN", "MUKEN_AGE_KEY", "SSH_AUTH_SOCK"} {
		t.Setenv(env, "")
	}
	t.Setenv("HOME", t.TempDir())
	old, stdin := dial, os.Stdin
	defer func() { dial, os.Stdin = old, stdin }()
	dial = func(context.Context, *ui.Printer, *config.Config, commonFlags) (remote.Runner, error) {
		return nil, errors.New("no server in this test")
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	os.Stdin = null
	back, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(back)

	for line, file := range lines {
		args := strings.Fields(line)
		if args[0] == "help" {
			continue
		}
		cmd, ok := commands[args[0]]
		if !ok {
			t.Errorf("%s: muken %s: unknown command", file, line)
			continue
		}
		if err := os.Chdir(t.TempDir()); err != nil {
			t.Fatal(err)
		}
		var err error
		captureStderr(t, func() { err = cmd.run(context.Background(), quietPrinter(), args[1:]) })
		if err == nil {
			continue
		}
		for _, bad := range []string{"unexpected argument", "not defined", "unknown subcommand", "needs an argument", "cannot read \""} {
			if strings.Contains(err.Error(), bad) {
				t.Errorf("%s: muken %s: %v", file, line, err)
			}
		}
	}
}
