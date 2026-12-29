// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

// Each question uses the keys of keys.go when the terminal can, and otherwise a plain line.

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

// ExitOnSignal ends the process on Ctrl+C or SIGTERM while a read from the user waits: the read
// blocks, so the command never looks at its context. restore puts the terminal back first, and may
// be nil. The returned function ends the watch.
func (p *Printer) ExitOnSignal(restore func()) (stop func()) {
	signals := make(chan os.Signal, 1)
	done := make(chan struct{})
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-signals:
			if restore != nil {
				restore()
			}
			p.cancel()
		case <-done:
		}
	}()
	return func() {
		signal.Stop(signals)
		close(done)
	}
}

func (p *Printer) cancel() {
	fmt.Fprintln(p.Out)
	p.Warn("cancelled")
	os.Exit(130)
}

// readLine shows a question and reads one line. Ctrl+D cancels, like Ctrl+C: the end of the
// input must never count as the default answer.
func (p *Printer) readLine(question, hint string) string {
	p.pause()
	defer p.ExitOnSignal(nil)()
	if hint != "" {
		question += " " + p.Paint(Dim, "["+hint+"]")
	}
	fmt.Fprintf(p.Out, "%s %s: ", p.Paint(Accent, "?"), p.fold("  "+question, 2)[2:])
	line, err := p.In.ReadString('\n')
	if err != nil {
		p.cancel()
	}
	return strings.TrimSpace(line)
}

// Ask returns the typed answer, or defaultValue when the input is empty or not a terminal.
func (p *Printer) Ask(label, defaultValue string) string {
	return p.AskValid(label, defaultValue, nil)
}

// AskValid is Ask that asks again while check rejects the answer. Without a terminal it returns
// the default unchecked, and the config check reports it later.
func (p *Printer) AskValid(label, defaultValue string, check func(string) error) string {
	if !p.Interactive {
		return defaultValue
	}
	if answer, ok := p.askText(label, defaultValue, check); ok {
		return answer
	}
	for {
		answer := p.readLine(label, defaultValue)
		if answer == "" {
			answer = defaultValue
		}
		if check == nil {
			return answer
		}
		err := check(answer)
		if err == nil {
			return answer
		}
		p.Info("  x %s", err)
	}
}

// Secret reads a value from the terminal without showing it. The question goes to stderr, so a
// redirected output stays clean. It reads key by key: term.ReadPassword ignores Ctrl+D.
func (p *Printer) Secret(label string) (string, error) {
	p.pause()
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", Wrap(err, "pipe the value instead: printf %s \"$VALUE\" | muken secrets set KEY", "cannot hide what you type")
	}
	restore := func() { term.Restore(fd, state) }
	stop := p.ExitOnSignal(restore)
	defer func() {
		stop()
		restore()
	}()
	fmt.Fprintf(p.Err, "%s %s (hidden): ", p.Paint(Accent, "?"), label)
	var value []rune
	for {
		switch k, c, err := p.readKey(); {
		case err != nil || k == keyCancel:
			fmt.Fprint(p.Err, "\r\n")
			restore()
			p.cancel()
		case k == keyEnter:
			fmt.Fprint(p.Err, "\r\n")
			return string(value), nil
		case k == keyBackspace && len(value) > 0:
			value = value[:len(value)-1]
		case k == keyRune || k == keySpace:
			value = append(value, c)
		}
	}
}

// Confirm asks a yes or no question. --yes answers yes.
func (p *Printer) Confirm(label string, defaultValue bool) bool {
	if p.Yes {
		return true
	}
	if !p.Interactive {
		return defaultValue
	}
	if yes, ok := p.askYesNo(label, defaultValue); ok {
		return yes
	}
	hint := "y/N"
	if defaultValue {
		hint = "Y/n"
	}
	for {
		switch strings.ToLower(p.readLine(label, hint)) {
		case "":
			return defaultValue
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
		p.Info("  Type y or n")
	}
}

func (p *Printer) list(label string, options []string) {
	p.pause()
	p.Info("%s", label)
	for i, option := range options {
		p.Info("  %2d) %s", i+1, option)
	}
}

// Choose asks for one option by its number and returns its index.
func (p *Printer) Choose(label string, options []string, defaultValue int) int {
	if !p.Interactive || len(options) == 0 {
		return defaultValue
	}
	if picked, ok := p.askList(label, options, defaultValue, false); ok {
		return picked[0]
	}
	p.list(label, options)
	for {
		answer := p.readLine("Number", strconv.Itoa(defaultValue+1))
		if answer == "" {
			return defaultValue
		}
		if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(options) {
			return n - 1
		}
		p.Info("  Type a number from 1 to %d", len(options))
	}
}

// Multi asks for any number of options, as numbers such as 1,3, and returns their indexes.
func (p *Printer) Multi(label string, options []string) []int {
	if !p.Interactive || len(options) == 0 {
		return nil
	}
	if picked, ok := p.askList(label, options, 0, true); ok {
		return picked
	}
	p.list(label, options)
	for {
		if picked, ok := parseNumbers(p.readLine("Numbers, such as 1,3", "none"), len(options)); ok {
			return picked
		}
		p.Info("  Type numbers from 1 to %d", len(options))
	}
}

// parseNumbers reads "1,3" or "1 3" into the indexes 0 and 2, in the order of the list.
func parseNumbers(text string, count int) ([]int, bool) {
	chosen := make([]bool, count)
	for _, field := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' }) {
		n, err := strconv.Atoi(field)
		if err != nil || n < 1 || n > count {
			return nil, false
		}
		chosen[n-1] = true
	}
	var picked []int
	for i, on := range chosen {
		if on {
			picked = append(picked, i)
		}
	}
	return picked, true
}
