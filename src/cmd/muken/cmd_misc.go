// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shinsenter/muken/internal/ci"
	"github.com/shinsenter/muken/internal/config"
	"github.com/shinsenter/muken/internal/provider"
	"github.com/shinsenter/muken/internal/remote"
	"github.com/shinsenter/muken/internal/secrets"
	"github.com/shinsenter/muken/internal/skill"
	"github.com/shinsenter/muken/internal/ui"
)

func publicKey(path string) (string, error) {
	paths := []string{path}
	if path == "" {
		home, _ := os.UserHomeDir()
		paths = nil
		for _, name := range []string{"id_ed25519.pub", "id_ecdsa.pub", "id_rsa.pub"} {
			paths = append(paths, filepath.Join(home, ".ssh", name))
		}
	}
	for _, keyFile := range paths {
		if data, err := os.ReadFile(keyFile); err == nil {
			return strings.TrimSpace(string(data)), nil
		}
	}
	return "", ui.Errf("create one with `ssh-keygen -t ed25519`, or pass --ssh-pubkey <file>", "no SSH public key found")
}

func pickChoice(p *ui.Printer, label string, list []provider.Choice, given string) (string, error) {
	if given != "" {
		return given, nil
	}
	if len(list) == 0 {
		return "", ui.Errf("", "the provider returned no choices for %s", label)
	}
	if !p.Interactive {
		return "", ui.Errf("pass the value as a flag, or run in a terminal to pick from a list", "%s is required", label)
	}
	options := make([]string, len(list))
	for i, choice := range list {
		options[i] = choice.ID + "  " + choice.Label
	}
	return list[p.Choose(label+"?", options, 0)].ID, nil
}

// serverFlags are the `server create` flags. Empty means ask.
type serverFlags struct {
	region, size, name, pubKey string
}

func cmdServer(ctx context.Context, p *ui.Printer, args []string) error {
	var global commonFlags
	var flags serverFlags
	flagSet := newFlags("server", &global)
	providerName := flagSet.String("provider", "", "digitalocean or hetzner")
	flagSet.StringVar(&flags.region, "region", "", "region or location")
	flagSet.StringVar(&flags.size, "size", "", "plan")
	flagSet.StringVar(&flags.name, "name", "", "server name")
	flagSet.StringVar(&flags.pubKey, "ssh-pubkey", "", "public key file to install")
	if err := parseSubcommand(flagSet, &global, p, args); err != nil {
		return err
	}
	subcommand := flagSet.Arg(0)
	if subcommand == "" {
		return ui.Errf("example: muken server create", "use create, delete, regions, sizes or key")
	}
	// The number of words each subcommand reads, itself included.
	words, ok := map[string]int{"create": 1, "regions": 1, "sizes": 1, "delete": 2, "key": 2}[subcommand]
	if !ok {
		return ui.Errf("example: muken server create", "unknown subcommand %q", subcommand)
	}
	if err := maxArgs(flagSet, words); err != nil {
		return err
	}
	if subcommand == "key" {
		return serverKey(p, global, flagSet.Arg(1))
	}
	if *providerName == "" {
		*providerName = provider.Names[p.Choose("Which provider?", provider.Names, 0)]
	}
	cloud, err := provider.New(*providerName)
	if err != nil {
		return err
	}

	switch subcommand {
	case "regions", "sizes":
		return listChoices(ctx, p, cloud, subcommand)
	case "delete":
		return deleteServer(ctx, p, cloud, flagSet.Args())
	case "create":
		return createServer(ctx, p, global, cloud, flags)
	}
	return nil
}

func listChoices(ctx context.Context, p *ui.Printer, cloud provider.Provider, what string) error {
	var list []provider.Choice
	var err error
	if what == "regions" {
		list, err = cloud.Regions(ctx)
	} else {
		list, err = cloud.Sizes(ctx)
	}
	if err != nil {
		return err
	}
	items := make([][2]string, len(list))
	for i, choice := range list {
		items[i] = [2]string{choice.ID, choice.Label}
	}
	p.List(items)
	return nil
}

// deleteServer expects args to be ["delete", "<id>"].
func deleteServer(ctx context.Context, p *ui.Printer, cloud provider.Provider, args []string) error {
	if len(args) < 2 {
		return ui.Errf("example: muken server delete 12345678", "give the server id")
	}
	id := args[1]
	if !p.Confirm("Delete server "+id+" and all its data?", false) {
		return ui.Errf("", "cancelled")
	}
	if err := cloud.Delete(ctx, id); err != nil {
		return err
	}
	p.OK("Deleted")
	return nil
}

func createServer(ctx context.Context, p *ui.Printer, global commonFlags, cloud provider.Provider, flags serverFlags) error {
	key, err := publicKey(flags.pubKey)
	if err != nil {
		return err
	}
	regions, err := cloud.Regions(ctx)
	if err != nil {
		return err
	}
	region, err := pickChoice(p, "Region", regions, flags.region)
	if err != nil {
		return err
	}
	sizes, err := cloud.Sizes(ctx)
	if err != nil {
		return err
	}
	size, err := pickChoice(p, "Plan", sizes, flags.size)
	if err != nil {
		return err
	}

	// The config file may not exist yet. Then we only print the host.
	cfg, cfgErr := loadConfig(p, global.config)
	name := flags.name
	if name == "" {
		defaultName := "muken"
		if cfgErr == nil {
			defaultName = cfg.App
		}
		name = p.Ask("Server name", defaultName)
	}
	if !p.Confirm(fmt.Sprintf("Create %s (%s, %s) at %s? This costs money until you delete it.", name, region, size, cloud.Name()), false) {
		return ui.Errf("", "cancelled")
	}

	p.Step("Creating the server (about a minute)")
	created, err := cloud.Create(ctx, provider.CreateOptions{Name: name, Region: region, Size: size, PublicKey: key})
	if err != nil {
		if created.ID != "" {
			p.Warn("a server with id %s may exist; remove it with: muken server delete --provider %s %s", created.ID, cloud.Name(), created.ID)
		}
		return err
	}
	p.OK("Server %s created at %s (id %s)", name, created.IP, created.ID)

	if cfgErr != nil {
		p.Info("\nPut this in muken.yaml:\n  server:\n    host: %s", created.IP)
		return nil
	}
	cfg.Server.Host = created.IP
	if err := writeConfig(global.config, "# muken config. Reference: https://github.com/shinsenter/muken/blob/main/docs/guide.md\n", cfg); err != nil {
		return err
	}
	p.OK("Saved the server address in %s", global.config)
	p.Step("Waiting for SSH")
	if err := waitSSH(ctx, p, cfg); err != nil {
		return err
	}
	p.Info("\nNext: muken up")
	return nil
}

// waitSSH retries for about three minutes while the new server boots.
func waitSSH(ctx context.Context, p *ui.Printer, cfg *config.Config) error {
	var last error
	for i := 0; i < 40; i++ {
		// We created this server a minute ago, so trust its first key.
		conn, err := remote.Dial(ctx, dialOptions(p, cfg, true))
		if err == nil {
			conn.Close()
			p.OK("SSH is ready")
			return nil
		}
		last = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
		}
	}
	return ui.Wrap(last, "try `muken doctor` in a minute", "SSH did not come up")
}

type doctor struct {
	p      *ui.Printer
	failed int
}

func (d *doctor) fail(err error) {
	d.failed++
	d.p.Fail(err)
}

func (d *doctor) result() error {
	if d.failed > 0 {
		return ui.Errf("fix the items above, then run `muken doctor` again", "%d check(s) failed", d.failed)
	}
	return nil
}

func cmdDoctor(ctx context.Context, p *ui.Printer, args []string) error {
	var global commonFlags
	flagSet := newFlags("doctor", &global)
	if err := parseFlags(flagSet, &global, p, args); err != nil {
		return err
	}
	if err := maxArgs(flagSet, 0); err != nil {
		return err
	}
	cfg, err := loadConfig(p, global.config)
	if err != nil {
		return err
	}
	p.Section("Config")
	p.Check("File", global.config+" is valid")
	p.Row("App", cfg.App)
	p.Row("Image", cfg.Image)
	p.Section("Local")

	d := &doctor{p: p}
	d.checkLocal(cfg, global)

	runner, err := dialServer(ctx, p, cfg, global)
	if err != nil {
		d.fail(err)
		return d.result()
	}
	defer runner.Close()
	p.Section("Server")
	p.Check("SSH login", "OK")
	d.checkServer(ctx, runner)
	d.checkDomains(cfg)
	return d.result()
}

func (d *doctor) checkLocal(cfg *config.Config, global commonFlags) {
	path := secretsPath(global)
	if _, err := secrets.Load(path); err != nil {
		d.fail(err)
	} else if _, err := os.Stat(path); err == nil {
		d.p.Check("Secrets file", "can be decrypted")
	}
	switch {
	case !cfg.Cloudflare.Enabled:
		d.p.Row("Cloudflare", "not used")
	case os.Getenv("CLOUDFLARE_API_TOKEN") == "":
		d.fail(ui.Errf("export CLOUDFLARE_API_TOKEN=...", "Cloudflare is enabled but CLOUDFLARE_API_TOKEN is not set"))
	default:
		d.p.Check("Cloudflare token", "set")
	}
}

func (d *doctor) checkServer(ctx context.Context, runner remote.Runner) {
	run := func(cmd string) string {
		out, _ := runner.Run(ctx, cmd)
		return strings.TrimSpace(out)
	}

	if dockerVersion := run("docker version --format '{{.Server.Version}}' 2>/dev/null"); dockerVersion != "" {
		d.p.Check("Docker", dockerVersion)
	} else {
		// A new server has no Docker yet. That is not a fault, so it is not counted as a failure.
		d.p.Warn("Docker is not installed. This server is not set up yet. Run `muken up` to set it up")
		return
	}

	switch {
	case run("docker inspect -f '{{.State.Running}}' muken-traefik 2>/dev/null") == "true":
		d.p.Check("Proxy", "RUNNING")
	case run("docker network inspect -f '{{.Name}}' muken 2>/dev/null") == "":
		// Docker is there but muken never set the server up, the same test that `up` uses.
		d.p.Warn("The proxy is not installed yet. Run `muken up` to set the server up")
	default:
		d.fail(ui.Errf("run `muken up` to set the server up again. It is safe to repeat", "the proxy is not running"))
	}

	free := run("df -Pm /opt 2>/dev/null | awk 'NR==2{print $4}'")
	if free == "" {
		return
	}
	var mb int
	fmt.Sscan(free, &mb)
	if mb < 2048 {
		d.fail(ui.Errf("free some space: docker system prune", "only %d MB free on the server", mb))
	} else {
		d.p.Check("Disk free", fmt.Sprintf("%d MB", mb))
	}
}

// checkDomains only warns, because DNS may not be ready yet.
func (d *doctor) checkDomains(cfg *config.Config) {
	ip, ipErr := serverIP(cfg)
	if len(cfg.Domains) > 0 {
		d.p.Section("Domains")
	}
	for _, domain := range cfg.Domains {
		addrs, err := net.LookupHost(domain)
		switch {
		case err != nil:
			advice := "Add an A record to " + ip + "."
			if cfg.Cloudflare.Enabled {
				advice = "Run `muken dns sync`."
			}
			d.p.Warn("%s does not resolve yet (Let's Encrypt needs DNS). %s", domain, advice)
		case cfg.Cloudflare.Enabled:
			d.p.Check(domain, "resolves to "+addrs[0])
		case ipErr == nil && !containsString(addrs, ip):
			d.p.Warn("%s points to %s, not to the server %s", domain, strings.Join(addrs, ", "), ip)
		default:
			d.p.Check(domain, "points to the server")
		}
	}
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func cmdSecrets(_ context.Context, p *ui.Printer, args []string) error {
	var global commonFlags
	flagSet := newFlags("secrets", &global)
	reveal := flagSet.Bool("reveal", false, "print values in `list`")
	if err := parseSubcommand(flagSet, &global, p, args); err != nil {
		return err
	}
	path := secretsPath(global)
	words := 1
	if flagSet.Arg(0) == "set" || flagSet.Arg(0) == "unset" {
		words = 2
	}
	if err := maxArgs(flagSet, words); err != nil {
		return err
	}
	switch flagSet.Arg(0) {
	case "init":
		return secretsInit(p, path)
	case "set":
		return secretsSet(p, path, flagSet.Args())
	case "unset":
		if flagSet.NArg() < 2 {
			return ui.Errf("example: muken secrets unset APP_KEY", "give a KEY")
		}
		return secretsUnset(path, flagSet.Arg(1))
	case "list":
		return secretsList(p, path, *reveal)
	}
	return ui.Errf("example: muken secrets init", "use init, set, unset or list")
}

func secretsInit(p *ui.Printer, secretsFile string) error {
	keyPath, err := secrets.Init(filepath.Dir(secretsFile), secretsFile)
	if err != nil {
		return err
	}
	p.OK("Created the key %s", keyPath)
	p.Info("Back it up. Without it nobody can read %s. Share it with teammates over a safe channel, and give CI the same text as MUKEN_AGE_KEY.", secrets.File)
	p.Warn("Add `.muken` to .dockerignore, so the key never goes into your app image. The folder has its own .gitignore.")
	return nil
}

// secretsSet takes KEY=VALUE, or KEY and reads the value from stdin.
// args is ["set", "<arg>"].
func secretsSet(p *ui.Printer, path string, args []string) error {
	if len(args) < 2 {
		return ui.Errf("example: muken secrets set APP_KEY=base64:...   or   printf %s \"$VALUE\" | muken secrets set APP_KEY", "give a KEY or KEY=VALUE")
	}
	key, value, hasValue := strings.Cut(args[1], "=")
	if !hasValue {
		var err error
		if value, err = readSecret(p, key); err != nil {
			return err
		}
		if value == "" {
			return ui.Errf("to store an empty value on purpose, run: muken secrets set "+key+"=", "no value for %q", key)
		}
	}
	if key == "" || strings.ContainsAny(value, "\r\n") {
		return ui.Errf("keep the value on one line", "invalid key or value")
	}
	entries, err := secrets.Load(path)
	if err != nil {
		return err
	}
	entries[key] = value
	if err := secrets.Save(path, entries); err != nil {
		return err
	}
	p.OK("Saved %s in %s", key, path)
	return nil
}

// readSecret asks without echo on a terminal, and otherwise reads stdin to its end.
func readSecret(p *ui.Printer, key string) (string, error) {
	if ui.InputIsTerminal() {
		return p.Secret("Value of " + key)
	}
	defer p.ExitOnSignal(nil)()
	input, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
	return strings.TrimRight(string(input), "\r\n"), err
}

func secretsUnset(path, key string) error {
	entries, err := secrets.Load(path)
	if err != nil {
		return err
	}
	delete(entries, key)
	return secrets.Save(path, entries)
}

func secretsList(p *ui.Printer, path string, reveal bool) error {
	entries, err := secrets.Load(path)
	if err != nil {
		return err
	}
	for key, value := range entries {
		if reveal {
			fmt.Fprintf(p.Out, "%s=%s\n", key, value) // never wrapped
		} else {
			p.Info("%s", key)
		}
	}
	return nil
}

func cmdRender(_ context.Context, p *ui.Printer, args []string) error {
	var global commonFlags
	flagSet := newFlags("render", &global)
	branch := flagSet.String("branch", "main", "branch that triggers a deploy (for ci)")
	if err := parseSubcommand(flagSet, &global, p, args); err != nil {
		return err
	}
	if err := maxArgs(flagSet, 1); err != nil {
		return err
	}
	switch flagSet.Arg(0) {
	case "skill":
		fmt.Fprint(p.Out, skill.Text)
		return nil
	case "ci":
	default:
		return ui.Errf("example: muken render ci > .github/workflows/muken-deploy.yml", "use ci or skill")
	}
	fmt.Fprint(p.Out, ci.GitHubWorkflow(*branch, version))
	fmt.Fprintln(p.Err, "Add the repository secrets MUKEN_SSH_KEY and (if you use secrets) MUKEN_AGE_KEY.")
	return nil
}
