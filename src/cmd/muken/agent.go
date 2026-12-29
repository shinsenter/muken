// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/shinsenter/muken/internal/skill"
	"github.com/shinsenter/muken/internal/ui"
)

// agents are the AI agent CLIs that the menu can start. Both take the first prompt as an argument.
var agents = []struct{ label, program string }{
	{"Start Claude Code", "claude"},
	{"Start Codex", "codex"},
}

// agentGrace is how long an agent has to exit after SIGTERM.
const agentGrace = 5 * time.Second

// agentItems offers the skill files, and each agent that is installed.
func agentItems() []menuItem {
	items := []menuItem{{label: "Add the AI agent skill (Claude Code, Codex)", action: writeSkill}}
	for _, agent := range agents {
		if path, err := exec.LookPath(agent.program); err == nil {
			items = append(items, menuItem{label: agent.label, action: func(p *ui.Printer) error {
				return startAgent(p, path, agent.program)
			}})
		}
	}
	return items
}

// writeSkill writes the skill into the project. It asks first, never replaces a
// file that differs unless the answer is yes, and never goes through a link.
func writeSkill(p *ui.Printer) error {
	var refused error
	for _, path := range skill.Paths {
		exists, err := checkSkillPath(path)
		if err != nil {
			p.Warn("%v", err)
			refused = ui.Errf("replace the link with a real folder or file, or use `muken render skill`", "the skill was not written everywhere")
			continue
		}
		var current []byte
		if exists {
			if current, err = os.ReadFile(path); err != nil {
				return err
			}
		}
		switch {
		case exists && string(current) == skill.Text:
			p.OK("%s is up to date", path)
			continue
		case exists && !p.Confirm(path+" exists and differs. Replace it?", false):
			p.Info("Kept %s", path)
			continue
		case !exists && !p.Confirm("Write "+path+"?", true):
			continue
		}
		if err := saveSkill(path, exists); err != nil {
			return err
		}
		p.OK("Wrote %s", path)
	}
	return refused
}

// checkSkillPath tells if the file exists. Every part of the path below the project
// must be a real folder, and the file a regular file: a link can point outside.
func checkSkillPath(path string) (bool, error) {
	parts := strings.Split(path, "/")
	for i := range parts {
		part := filepath.Join(parts[:i+1]...)
		info, err := os.Lstat(part)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return false, nil
		case err != nil:
			return false, err
		case i < len(parts)-1 && !info.IsDir(), i == len(parts)-1 && !info.Mode().IsRegular():
			return false, fmt.Errorf("%s is a link or not the expected kind of file, so %s is left alone", part, path)
		}
	}
	return true, nil
}

// saveSkill never follows a link at the file: a new file is created exclusively,
// and a replaced one is renamed over.
func saveSkill(path string, replace bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var file *os.File
	var err error
	if replace {
		file, err = os.CreateTemp(dir, ".SKILL-*")
	} else {
		file, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	}
	if err != nil {
		return err
	}
	_, err = file.WriteString(skill.Text)
	err = errors.Join(err, file.Chmod(0o644), file.Close())
	if !replace {
		return err
	}
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	if err != nil {
		os.Remove(file.Name())
	}
	return err
}

// startAgent hands the terminal to the agent until it exits. The agent inherits the environment.
// Ctrl+C reaches the agent from the terminal. SIGTERM reaches only muken, so it is passed on.
func startAgent(p *ui.Printer, path, name string) error {
	p.Info("$ %s %q", name, skill.Prompt)
	command := exec.Command(path, skill.Prompt)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	terminate := make(chan os.Signal, 1)
	signal.Notify(terminate, syscall.SIGTERM)
	defer signal.Stop(terminate)
	if err := command.Start(); err != nil {
		return ui.Errf("run `"+name+"` yourself to see why", "%s did not start: %v", name, err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return ui.Errf("run `"+name+"` yourself to see why", "%s stopped: %v", name, err)
		}
		return nil
	case sig := <-terminate:
		if command.Process.Signal(sig) != nil { // Windows cannot send it
			_ = command.Process.Kill()
		}
		select {
		case <-done:
		case <-time.After(agentGrace):
			_ = command.Process.Kill()
			<-done
		}
		return fmt.Errorf("terminated, and stopped %s", name)
	}
}
