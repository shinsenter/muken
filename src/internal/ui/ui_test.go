// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

// text drops the color and cursor codes, so a test reads what the user reads.
func withoutCodes(s string) string { return ansiPattern.ReplaceAllString(s, "") }

func newPlainPrinter() (*Printer, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	return &Printer{Out: &out, Err: &errOut}, &out, &errOut
}

func TestPlainOutputHasNoEscapeCodesOrSpinner(t *testing.T) {
	p, out, errOut := newPlainPrinter()
	p.Step("Pulling image")
	p.OK("Done")
	p.Fail(Errf("run it again", "failed"))
	if got := out.String(); got != "-> Pulling image\nok Done\n" {
		t.Fatalf("stdout changed: %q", got)
	}
	if got := errOut.String(); got != "FAIL failed\n  hint: run it again\n" {
		t.Fatalf("stderr changed: %q", got)
	}
	if strings.Contains(out.String()+errOut.String(), "\x1b") {
		t.Fatal("no escape codes without a color terminal")
	}
}

func TestColorStepIsRewrittenWithTheResult(t *testing.T) {
	redrawInterval = 5 * time.Millisecond
	var out, errOut bytes.Buffer
	p := &Printer{Out: &out, Err: &errOut, Color: true}
	p.Step("Pulling image")
	time.Sleep(30 * time.Millisecond)
	p.OK("Done")
	got := withoutCodes(out.String())
	if !strings.Contains(got, "⠋ Pulling image") {
		t.Fatalf("a spinner frame is expected: %q", got)
	}
	if !strings.Contains(got, "✓") || !strings.Contains(got, "Pulling image") || !strings.Contains(got, "ms") {
		t.Fatalf("the finished step must show a check mark and a time: %q", got)
	}
	if p.spin != nil {
		t.Fatal("the spinner must be gone after the step ends")
	}
}

func TestFailMarksTheRunningStepAsFailed(t *testing.T) {
	redrawInterval = 5 * time.Millisecond
	var out, errOut bytes.Buffer
	p := &Printer{Out: &out, Err: &errOut, Color: true}
	p.Step("Running migrations")
	p.Fail(errors.New("boom"))
	if !strings.Contains(withoutCodes(out.String()), "✗ Running migrations") {
		t.Fatalf("the step must end with a cross: %q", out.String())
	}
	if !strings.Contains(errOut.String(), "boom") {
		t.Fatalf("the error must be printed: %q", errOut.String())
	}
}

func TestFinishClosesAStepAtTheEndOfACommand(t *testing.T) {
	redrawInterval = 5 * time.Millisecond
	var out bytes.Buffer
	p := &Printer{Out: &out, Err: &bytes.Buffer{}, Color: true}
	p.Step("Starting the proxy")
	p.Finish(true)
	if !strings.Contains(withoutCodes(out.String()), "✓ Starting the proxy") || p.spin != nil {
		t.Fatalf("Finish must end the step: %q", out.String())
	}
	p.Finish(true) // calling it with no step is harmless
}

func TestTableAlignsColumns(t *testing.T) {
	p, out, _ := newPlainPrinter()
	p.Table([]string{"NAME", "STATE"}, [][]string{{"web-1", "running"}, {"mariadb", "exited"}, {"short"}})
	want := "NAME     STATE\nweb-1    running\nmariadb  exited\nshort    \n"
	if out.String() != want {
		t.Fatalf("got:\n%q\nwant:\n%q", out.String(), want)
	}
}

func TestSummaryUsesDottedRows(t *testing.T) {
	p, out, _ := newPlainPrinter()
	p.Summary("Release r1 is live", [][2]string{{"Image", "app:1"}, {"Open", "http://x"}})
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || lines[0] != "ok Release r1 is live" {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
	if !strings.HasPrefix(lines[1], "  Image ..") || !strings.HasSuffix(lines[1], ".. app:1") {
		t.Errorf("label left, value right: %q", lines[1])
	}
	if len(lines[1]) != 78 || len(lines[2]) != 78 {
		t.Errorf("rows must fill the line width (80 columns minus the margin): %d, %d", len(lines[1]), len(lines[2]))
	}
}

func TestSectionAndRow(t *testing.T) {
	p, out, _ := newPlainPrinter()
	p.Section("Environment")
	p.Row("PHP", "8.4")
	got := strings.Split(out.String(), "\n")
	if got[0] != "" || !strings.HasPrefix(got[1], "  Environment ..") {
		t.Fatalf("section: %q", got)
	}
	if !strings.HasPrefix(got[2], "  PHP ..") || !strings.HasSuffix(got[2], ".. 8.4") {
		t.Fatalf("row: %q", got[2])
	}
}

func TestRowCountsVisibleCharactersOnly(t *testing.T) {
	var a, b bytes.Buffer
	(&Printer{Out: &a, Err: &b}).Row("State", "OK")
	var c bytes.Buffer
	colored := &Printer{Out: &c, Err: &b, Color: true}
	colored.Row("State", colored.Paint(Accent, "OK"))
	if withoutCodes(c.String()) != a.String() {
		t.Fatalf("color codes must not change the layout:\n%q\n%q", withoutCodes(c.String()), a.String())
	}
}

func TestPromptsReturnDefaultsWithoutATerminal(t *testing.T) {
	p, out, _ := newPlainPrinter()
	if p.Ask("Name?", "app") != "app" || p.Choose("Pick", []string{"a", "b"}, 1) != 1 || p.Confirm("Sure?", true) != true || p.Multi("Many", []string{"a"}) != nil {
		t.Fatal("defaults expected")
	}
	if out.Len() != 0 {
		t.Fatalf("nothing is printed without a terminal: %q", out.String())
	}
	p.Yes = true
	if !p.Confirm("Sure?", false) {
		t.Fatal("--yes answers yes")
	}
}

// Cron and `</dev/null >/dev/null` must get the defaults, not a question that ends at once.
func TestDevNullAndPipesAreNotTerminals(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	defer write.Close()
	for _, f := range []*os.File{null, read, write} {
		if isTerminal(f) {
			t.Errorf("%s is not a terminal", f.Name())
		}
	}
}

// answering returns a printer on a pretend terminal that types the given lines.
func answering(lines string) (*Printer, *bytes.Buffer) {
	p, out, _ := newPlainPrinter()
	p.Interactive = true
	p.In = bufio.NewReader(strings.NewReader(lines))
	return p, out
}

func TestPromptsReadOneLine(t *testing.T) {
	p, _ := answering("web\n\n")
	if a, b := p.Ask("Name?", "app"), p.Ask("Name?", "app"); a != "web" || b != "app" {
		t.Fatalf("got %q %q", a, b)
	}
	p, out := answering("maybe\nn\n\n")
	if p.Confirm("Sure?", true) || !p.Confirm("Sure?", true) {
		t.Fatal("n is no, an empty line is the default")
	}
	if !strings.Contains(out.String(), "Type y or n") {
		t.Fatalf("a wrong answer asks again: %q", out.String())
	}
}

func TestPickFromANumberedList(t *testing.T) {
	p, out := answering("9\n2\n\n3, 1\n")
	options := []string{"a", "b", "c"}
	if got := p.Choose("Pick", options, 0); got != 1 {
		t.Fatalf("Choose = %d", got)
	}
	if got := p.Choose("Pick", options, 2); got != 2 {
		t.Fatalf("default = %d", got)
	}
	if got := p.Multi("Many", options); !reflect.DeepEqual(got, []int{0, 2}) {
		t.Fatalf("Multi = %v", got)
	}
	if !strings.Contains(out.String(), " 2) b") {
		t.Fatalf("the list is numbered: %q", out.String())
	}
}

// The test binary runs itself: a prompt that waits must end on a signal and on the end of input.
func TestPromptEndsOnSignalAndEndOfInput(t *testing.T) {
	if os.Getenv("MUKEN_TEST_PROMPT") == "1" {
		p := New()
		p.Interactive = true
		p.Confirm("Waiting?", true)
		os.Exit(0) // the prompt must not return an answer
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send these signals to a process")
	}
	for name, end := range map[string]func(*os.Process, io.Closer) error{
		"SIGINT":       func(p *os.Process, _ io.Closer) error { return p.Signal(os.Interrupt) },
		"SIGTERM":      func(p *os.Process, _ io.Closer) error { return p.Signal(syscall.SIGTERM) },
		"end of input": func(_ *os.Process, in io.Closer) error { return in.Close() },
	} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPromptEndsOnSignalAndEndOfInput$")
		cmd.Env = append(os.Environ(), "MUKEN_TEST_PROMPT=1")
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		hung := time.AfterFunc(10*time.Second, func() { cmd.Process.Kill() })
		if _, err := out.Read(make([]byte, 1)); err != nil { // the question is on screen
			t.Fatal(err)
		}
		if err := end(cmd.Process, in); err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, out)
		cmd.Wait()
		hung.Stop()
		if code := cmd.ProcessState.ExitCode(); code != 130 {
			t.Errorf("%s: exit code %d, want 130", name, code)
		}
	}
}

func TestPhasesAreNumberedOnATerminalOnly(t *testing.T) {
	for _, terminal := range []bool{true, false} {
		p, out, _ := newPlainPrinter()
		p.Interactive = terminal
		p.Steps(2)
		p.Phase("Pull")
		p.Step("Drain")
		p.Phase("Switch")
		if got := strings.Contains(out.String(), "[1/2] Pull") && strings.Contains(out.String(), "[2/2] Switch"); got != terminal {
			t.Errorf("terminal=%v: %q", terminal, out.String())
		}
	}
}

// colorPrinter is a printer on a pretend color terminal of the given width.
func colorPrinter(cols int) (*Printer, *bytes.Buffer) {
	p, out, _ := newPlainPrinter()
	p.Color, p.cols, p.Err = true, cols, out
	return p, out
}

func TestSpinnerLineFitsTheTerminal(t *testing.T) {
	p, out := colorPrinter(40)
	p.spinnerLine(&spinner{title: "Pulling " + strings.Repeat("long/image", 12), start: time.Now()}, 0)
	line := withoutCodes(strings.ReplaceAll(out.String(), "\r", ""))
	line = strings.ReplaceAll(line, "\x1b[2K", "")
	if utf8.RuneCountInString(line) > 39 || !strings.Contains(line, "…") {
		t.Fatalf("%d characters: %q", utf8.RuneCountInString(line), line)
	}
}

// Output under a running step, such as the logs of a failed health check, must not mark it done.
func TestFailedStepNeverShowsSuccess(t *testing.T) {
	p, out := colorPrinter(80)
	p.Step("Waiting for health checks")
	p.Info("Last log lines of web:")
	p.Warn("something odd")
	p.Finish(false)
	p.Fail(errors.New("web stopped"))
	got := withoutCodes(out.String())
	if strings.Contains(got, "✓") || !strings.Contains(got, "✗ Waiting for health checks") || !strings.Contains(got, "Last log lines of web:") {
		t.Fatalf("got %q", got)
	}
}

func TestTextWrapsBetweenWords(t *testing.T) {
	const text = "  muken server create     get a server and fill in server.host"
	p, out := colorPrinter(40)
	p.Info(text)
	p.ListWidth(0, [][2]string{{"status", "Show the running release and containers"}})
	p.Section("Common flags (put them before other arguments)")
	words := strings.Fields(withoutCodes(out.String()))
	for _, line := range strings.Split(withoutCodes(out.String()), "\n") {
		if utf8.RuneCountInString(line) > 40 {
			t.Errorf("too wide: %q", line)
		}
	}
	for _, word := range []string{"server.host", "containers", "arguments)"} {
		if !slices.Contains(words, word) {
			t.Errorf("%q was cut in %q", word, out.String())
		}
	}
	plain, buffer, _ := newPlainPrinter()
	plain.Info(text)
	if buffer.String() != text+"\n" {
		t.Errorf("without a terminal nothing wraps: %q", buffer.String())
	}
}

func TestElapsed(t *testing.T) {
	cases := map[time.Duration]string{250 * time.Millisecond: "250ms", 12 * time.Second: "12s", 74 * time.Second: "1m14s"}
	for d, want := range cases {
		if got := elapsed(d); got != want {
			t.Errorf("elapsed(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestCommandIsSilentUnlessVerbose(t *testing.T) {
	p, out, errOut := newPlainPrinter()
	p.Command("docker ps", "web", nil, time.Second)
	p.Debug("hello")
	if out.String()+errOut.String() != "" {
		t.Fatalf("nothing expected without verbose: %q %q", out.String(), errOut.String())
	}
}

func TestVerboseCommandShowsTimeTailAndError(t *testing.T) {
	p, out, errOut := newPlainPrinter()
	p.Verbose = true
	var b strings.Builder
	for i := 1; i <= 20; i++ {
		b.WriteString("line " + strings.Repeat("x", 1) + "\n")
	}
	p.Command("docker   logs\n web", b.String(), errors.New("exit 1"), 1500*time.Millisecond)
	got := errOut.String()
	for _, want := range []string{"$ docker logs web  (2s)", "... 8 earlier lines", "| line x", "! exit 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if out.String() != "" {
		t.Fatal("verbose lines belong on stderr")
	}
}

func TestVerboseStepIsPlainEvenOnAColorTerminal(t *testing.T) {
	var out bytes.Buffer
	p := &Printer{Out: &out, Err: &bytes.Buffer{}, Color: true, Verbose: true}
	p.Step("Pulling image")
	if p.spin != nil || !strings.Contains(withoutCodes(out.String()), "→ Pulling image\n") {
		t.Fatalf("a spinner would overwrite the verbose lines: %q", out.String())
	}
}

func TestAccentFromEnv(t *testing.T) {
	for in, want := range map[string]string{"208": "38;5;208", "0": "38;5;0", "": "38;5;154", "256": "38;5;154", "red": "38;5;154", "1m\x1b[2J": "38;5;154"} {
		if got := accent(in); got != want {
			t.Errorf("accent(%q) = %q, want %q", in, got, want)
		}
	}
}
