// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/shinsenter/muken/internal/skill"
)

func TestRenderSkill(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	p := quietPrinter()
	var out strings.Builder
	p.Out = &out
	if err := cmdRender(context.Background(), p, []string{"skill"}); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "---\nname: muken\ndescription: ") {
		t.Errorf("no frontmatter: %.80q", out.String())
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Errorf("render changed files: %v", left)
	}
}

func TestRenderSkillNamesRealCommands(t *testing.T) {
	found := regexp.MustCompile("`muken ([a-z]+)").FindAllStringSubmatch(skill.Text, -1)
	if len(found) == 0 {
		t.Fatal("no commands in the skill")
	}
	for _, match := range found {
		if _, ok := commands[match[1]]; !ok && match[1] != "help" {
			t.Errorf("the skill names an unknown command %q", match[1])
		}
	}
}

func TestWriteSkill(t *testing.T) {
	t.Chdir(t.TempDir())
	answer := func(lines string) {
		t.Helper()
		p := quietPrinter()
		p.Interactive = true
		p.In = bufio.NewReader(strings.NewReader(lines))
		if err := writeSkill(p); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		data, _ := os.ReadFile(path)
		return string(data)
	}

	answer("n\nn\n")
	if _, err := os.Stat(".claude"); err == nil {
		t.Error("wrote after a no")
	}
	answer("y\ny\n")
	for _, path := range skill.Paths {
		if read(path) != skill.Text {
			t.Errorf("%s not written", path)
		}
	}
	mine := skill.Paths[0]
	if err := os.WriteFile(mine, []byte("my own"), 0o644); err != nil {
		t.Fatal(err)
	}
	answer("\n") // Enter keeps the file
	if read(mine) != "my own" {
		t.Error("replaced without a yes")
	}
	answer("y\n")
	if read(mine) != skill.Text {
		t.Error("not replaced after a yes")
	}
}

func TestStartAgent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake agent is a shell script")
	}
	bin := t.TempDir()
	record := filepath.Join(bin, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$#\" \"$@\" > '" + record + "'\n"
	for _, agent := range agents {
		if err := os.WriteFile(filepath.Join(bin, agent.program), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	items := agentItems()[1:]
	if len(items) != len(agents) {
		t.Fatalf("got %d agents", len(items))
	}
	for _, item := range items {
		os.Remove(record)
		if err := item.action(quietPrinter()); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(record)
		if err != nil || string(got) != "1\n"+skill.Prompt+"\n" {
			t.Errorf("%s got %q %v", item.label, got, err)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if len(agentItems()) != 1 {
		t.Error("offered an agent that is not installed")
	}
}

func TestWriteSkillRefusesLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("links need a privilege")
	}
	parts := strings.Split(skill.Paths[0], "/")
	for i := range parts {
		link := filepath.Join(parts[:i+1]...)
		t.Run(link, func(t *testing.T) {
			outside := t.TempDir()
			t.Chdir(t.TempDir())
			target := outside
			victim := filepath.Join(append([]string{outside}, parts[i+1:]...)...)
			if i == len(parts)-1 {
				victim = filepath.Join(outside, "victim")
				target = victim
				if err := os.WriteFile(victim, []byte("my own"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			p := quietPrinter()
			p.Interactive = true
			p.In = bufio.NewReader(strings.NewReader("y\ny\n"))
			if err := writeSkill(p); err == nil {
				t.Error("no error for a link")
			}
			got, err := os.ReadFile(victim)
			if i == len(parts)-1 && string(got) != "my own" {
				t.Errorf("outside file changed: %.40q", got)
			}
			if i < len(parts)-1 && err == nil {
				t.Error("wrote outside the project")
			}
			if _, err := os.Stat(skill.Paths[1]); err != nil {
				t.Errorf("the other file: %v", err)
			}
		})
	}
}

func TestStartAgentPassesSIGTERM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake agent is a shell script")
	}
	dir := t.TempDir()
	ready, got := filepath.Join(dir, "ready"), filepath.Join(dir, "got")
	fake := filepath.Join(dir, "claude")
	script := "#!/bin/sh\ntrap ': > \"" + got + "\"; exit 0' TERM\n: > '" + ready + "'\nwhile :; do sleep 0.1; done\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- startAgent(quietPrinter(), fake, "claude") }()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the fake agent did not start")
		}
	}
	self, err := os.FindProcess(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	if err := self.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Error("no error after SIGTERM")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("still waiting for the agent")
	}
	if _, err := os.Stat(got); err != nil {
		t.Error("the agent did not get SIGTERM")
	}
}
