//go:build darwin || linux

// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// ptyChild is the program on the other end of the pseudo terminal.
func ptyChild(widget string) {
	fmt.Printf("PID=%d\r\n", os.Getpid())
	p := New()
	var answer any
	switch widget {
	case "choose":
		answer = p.Choose("Pick one", []string{"alpha", "beta", "gamma"}, 0)
	case "multi":
		answer = p.Multi("Pick any", []string{"alpha", "beta", "gamma"})
	case "long":
		options := make([]string, 34)
		for i := range options {
			options[i] = fmt.Sprintf("option-%-10d a title that is long enough to need a second line", i)
		}
		answer = p.Choose("Pick one", options, 0)
	case "text":
		answer = p.AskValid("Name", "shop", func(s string) error {
			if s == "BAD" {
				return fmt.Errorf("no capitals")
			}
			return nil
		})
	case "confirm":
		answer = p.Confirm("Sure?", false)
	case "secret":
		value, err := p.Secret("Token")
		if err != nil {
			os.Exit(1)
		}
		answer = len(value)
	}
	fmt.Printf("RESULT=%v\n", answer)
	os.Exit(0)
}

type screen struct {
	mu   sync.Mutex
	text strings.Builder
}

func (s *screen) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.String()
}

func (s *screen) waitFor(t *testing.T, text string) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !strings.Contains(s.String(), text); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%q never appeared in %q", text, s.String())
		}
	}
}

// The shell stays as the owner of the terminal, so the settings can be read after muken has
// ended. It prints them before and after, and the exit code of muken between them.
const ptyScript = `trap : INT; stty -g; "$0" -test.run='^TestKeysOnATerminal$'; code=$?; echo "EXIT=$code"; stty -g; echo DONE`

var ptyResult = regexp.MustCompile(`(?s)^([0-9a-z=:]+)\r?\n.*EXIT=(\d+)\r?\n([0-9a-z=:]+)\r?\nDONE`)

// onPty runs one widget on a real terminal. It returns what was on screen and the exit code,
// and fails when the terminal settings are not what they were before.
func onPty(t *testing.T, widget string, env []string, drive func(*screen, *os.File, *os.Process)) (string, int) {
	t.Helper()
	master, slave, err := openPty()
	if err != nil {
		t.Skipf("no pseudo terminal here: %v", err)
	}
	defer master.Close()
	cmd := exec.Command("sh", "-c", ptyScript, os.Args[0])
	cmd.Env = append(append(os.Environ(), "TERM=xterm", "NO_COLOR=", "MUKEN_TEST_PTY="+widget), env...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	slave.Close()
	shown := &screen{}
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := master.Read(buffer)
			shown.mu.Lock()
			shown.text.Write(buffer[:n])
			shown.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	hung := time.AfterFunc(20*time.Second, func() { cmd.Process.Kill() })
	defer hung.Stop()
	shown.waitFor(t, "?") // every question starts with one
	child, err := strconv.Atoi(ptyPID.FindStringSubmatch(shown.String())[1])
	if err != nil {
		t.Fatal(err)
	}
	process, err := os.FindProcess(child)
	if err != nil {
		t.Fatal(err)
	}
	drive(shown, master, process)
	shown.waitFor(t, "DONE")
	cmd.Wait()
	found := ptyResult.FindStringSubmatch(shown.String())
	if found == nil {
		t.Fatalf("unreadable screen: %q", shown.String())
	}
	if settled(found[1]) != settled(found[3]) {
		t.Errorf("%s: the terminal was not restored: %s, then %s", widget, found[1], found[3])
	}
	code, _ := strconv.Atoi(found[2])
	return shown.String(), code
}

// settled drops PENDIN, a flag the macOS kernel sets by itself when line input comes back.
func settled(settings string) string {
	return regexp.MustCompile(`lflag=[0-9a-f]+`).ReplaceAllStringFunc(settings, func(flag string) string {
		n, _ := strconv.ParseUint(flag[len("lflag="):], 16, 64)
		return fmt.Sprintf("lflag=%x", n&^uint64(syscall.PENDIN))
	})
}

var ptyPID = regexp.MustCompile(`PID=(\d+)`)

func typing(keys ...string) func(*screen, *os.File, *os.Process) {
	return func(_ *screen, master *os.File, _ *os.Process) {
		for _, k := range keys {
			time.Sleep(50 * time.Millisecond)
			master.WriteString(k)
		}
	}
}

func TestKeysOnATerminal(t *testing.T) {
	if widget := os.Getenv("MUKEN_TEST_PTY"); widget != "" {
		ptyChild(widget)
	}
	const up, down, enter = "\x1b[A", "\x1b[B", "\r"
	answers := []struct {
		widget, want string
		keys         []string
	}{
		{"choose", "RESULT=1", []string{down, enter}},
		{"choose", "RESULT=2", []string{up, enter}},
		{"multi", "RESULT=[0 1]", []string{" ", down, " ", enter}},
		{"multi", "RESULT=[]", []string{enter}},
		{"text", "RESULT=shop", []string{enter}},
		{"text", "RESULT=ok", []string{"BAD", enter, "\x7f\x7f\x7f", "ok", enter}},
		{"confirm", "RESULT=true", []string{"y", enter}},
		{"confirm", "RESULT=false", []string{enter}},
		{"secret", "RESULT=6", []string{"s3cret", enter}},
	}
	for _, a := range answers {
		shown, code := onPty(t, a.widget, nil, typing(a.keys...))
		if code != 0 || !strings.Contains(shown, a.want) {
			t.Errorf("%s %q: code %d, want %s in %q", a.widget, a.keys, code, a.want, shown)
		}
		if a.widget == "secret" && strings.Contains(shown, "s3cret") {
			t.Errorf("a secret must never be echoed: %q", shown)
		}
		if a.want == "RESULT=ok" && !strings.Contains(shown, "no capitals") {
			t.Errorf("a wrong answer shows why: %q", shown)
		}
	}

	signal := func(s os.Signal) func(*screen, *os.File, *os.Process) {
		return func(_ *screen, _ *os.File, p *os.Process) {
			time.Sleep(50 * time.Millisecond)
			p.Signal(s)
		}
	}
	cancels := map[string]func(*screen, *os.File, *os.Process){
		"Ctrl+C": typing("\x03"), "Ctrl+D": typing("\x04"), "Esc": typing("\x1b"),
		"SIGINT": signal(os.Interrupt), "SIGTERM": signal(syscall.SIGTERM),
	}
	for name, drive := range cancels {
		for _, widget := range []string{"choose", "multi", "text", "confirm", "secret"} {
			if shown, code := onPty(t, widget, nil, drive); code != 130 {
				t.Errorf("%s at %s: exit %d in %q", name, widget, code, shown)
			}
		}
	}
	shown, code := onPty(t, "long", nil, typing(enter))
	if code != 0 || !strings.Contains(shown, "1-10 of 34") {
		t.Errorf("a long list says there is more: %d %q", code, shown)
	}
	shown, code = onPty(t, "multi", nil, typing(enter))
	if code != 0 || !strings.Contains(shown, "none") {
		t.Errorf("an empty pick says none: %d %q", code, shown)
	}
	// A cancelled list is erased: after the last redraw no option is left.
	shown, _ = onPty(t, "choose", nil, typing("\x03"))
	if last := shown[strings.LastIndex(shown, "\x1b[J"):]; strings.Contains(last, "alpha") {
		t.Errorf("the choices stay on screen: %q", last)
	}

	shown, code = onPty(t, "choose", []string{"TERM=dumb"}, typing("2\n"))
	if code != 0 || !strings.Contains(shown, "RESULT=1") || !strings.Contains(shown, "2) beta") || strings.Contains(shown, "\x1b") {
		t.Errorf("TERM=dumb is a numbered list with no escape code: %d %q", code, shown)
	}
	if shown, code := onPty(t, "choose", []string{"TERM=dumb"}, typing("\x03")); code != 130 {
		t.Errorf("Ctrl+C at a line question: %d %q", code, shown)
	}
	shown, code = onPty(t, "choose", []string{"NO_COLOR=1"}, typing(down, enter))
	if code != 0 || !strings.Contains(shown, "RESULT=1") || strings.Contains(shown, "\x1b[38;") {
		t.Errorf("NO_COLOR keeps the keys and drops the colors: %d %q", code, shown)
	}
}
