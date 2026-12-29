// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

// The questions of a capable terminal: arrows move, Enter confirms. prompt.go holds the
// numbered lines that are used where raw mode or ANSI is missing.

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/term"
)

type key int

const (
	keyNone key = iota
	keyRune
	keyEnter
	keyBackspace
	keyUp
	keyDown
	keyLeft
	keyRight
	keySpace
	keyCancel
)

// maxRows is how many options show at once. A longer list scrolls.
const maxRows = 10

// stdinRaw puts the terminal in raw mode and hides the cursor. The returned function undoes both.
func (p *Printer) stdinRaw() (func(), bool) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, false
	}
	fmt.Fprint(p.Out, "\x1b[?25l")
	return func() {
		fmt.Fprint(p.Out, "\x1b[?25h")
		term.Restore(fd, state)
	}, true
}

// readKey reads one key press. An arrow key arrives as ESC [ A in one read, so an ESC with
// nothing behind it is the Esc key itself.
func (p *Printer) readKey() (key, rune, error) {
	r, _, err := p.In.ReadRune()
	if err != nil {
		return keyNone, 0, err
	}
	switch r {
	case '\r', '\n':
		return keyEnter, 0, nil
	case 0x7f, 0x08:
		return keyBackspace, 0, nil
	case 0x03, 0x04:
		return keyCancel, 0, nil
	case ' ':
		return keySpace, ' ', nil
	case 0x1b:
		return p.readEscape(), 0, nil
	}
	if r < ' ' {
		return keyNone, 0, nil
	}
	return keyRune, r, nil
}

func (p *Printer) readEscape() key {
	if p.In.Buffered() == 0 {
		return keyCancel
	}
	if c, _ := p.In.ReadByte(); c != '[' && c != 'O' {
		return keyNone
	}
	// Parameters come first, then one letter or '~' ends the sequence.
	for p.In.Buffered() > 0 {
		c, _ := p.In.ReadByte()
		if c < 0x40 {
			continue
		}
		switch c {
		case 'A':
			return keyUp
		case 'B':
			return keyDown
		case 'C':
			return keyRight
		case 'D':
			return keyLeft
		}
		break
	}
	return keyNone
}

// ask draws a question and feeds key presses to handle until it returns an answer. ok is false
// where raw mode is missing, and then the caller asks with plain lines.
func (p *Printer) ask(label string, body func() []string, handle func(key, rune) (answer string, done bool)) (ok bool) {
	if p.raw == nil {
		return false
	}
	restore, ok := p.raw()
	if !ok {
		return false
	}
	p.pause()
	width, up := p.width(), 0
	var screen sync.Mutex // the signal handler draws too
	draw := func(lines []string) {
		screen.Lock()
		defer screen.Unlock()
		if up > 0 {
			fmt.Fprintf(p.Out, "\x1b[%dA", up)
		}
		// Raw mode does not turn "\n" into a new line, so both characters are written.
		fmt.Fprint(p.Out, "\r\x1b[J", strings.Join(lines, "\r\n"))
		up = len(lines) - 1
	}
	head := func() []string {
		lines := wrap(label, width-3)
		lines[0] = p.Paint(Accent, "?") + " " + lines[0]
		for i := 1; i < len(lines); i++ {
			lines[i] = "  " + lines[i]
		}
		return lines
	}
	// A cancelled question keeps its title and loses its choices.
	leave := func() {
		draw(append(head(), ""))
		restore()
	}
	stop := p.ExitOnSignal(leave)
	defer func() {
		stop()
		restore()
	}()
	for {
		draw(append(head(), body()...))
		k, c, err := p.readKey()
		if err != nil || k == keyCancel {
			leave()
			p.cancel()
		}
		if answer, done := handle(k, c); done {
			if answer == "" {
				answer = "none"
			}
			lines := head()
			for _, part := range strings.Split(answer, "\n") {
				for _, line := range wrapLine("  "+part, width-1, 4) {
					lines = append(lines, p.Paint(Accent, line))
				}
			}
			draw(lines)
			fmt.Fprint(p.Out, "\r\n")
			return true
		}
	}
}

// askText edits one line. A wrong answer shows one line under it and stays.
func (p *Printer) askText(label, defaultValue string, check func(string) error) (answer string, ok bool) {
	var typed []rune
	problem := ""
	cursor := "_"
	if p.Color {
		cursor = "\x1b[7m \x1b[0m"
	}
	ok = p.ask(label, func() []string {
		room := p.width() - 4
		line := "  " + clipLeft(string(typed), room) + cursor
		if len(typed) == 0 && defaultValue != "" {
			line = "  " + cursor + p.Paint(Dim, truncate(defaultValue, room))
		}
		if problem == "" {
			return []string{line}
		}
		lines := []string{line}
		for _, part := range wrapLine("  x "+problem, p.width()-1, 4) {
			lines = append(lines, p.Paint(Danger, part))
		}
		return lines
	}, func(k key, c rune) (string, bool) {
		switch {
		case k == keyEnter:
			answer = strings.TrimSpace(string(typed))
			if answer == "" {
				answer = defaultValue
			}
			if check != nil {
				if err := check(answer); err != nil {
					problem = err.Error()
					return "", false
				}
			}
			return answer, true
		case k == keyBackspace && len(typed) > 0:
			typed, problem = typed[:len(typed)-1], ""
		case k == keyRune || k == keySpace:
			typed, problem = append(typed, c), ""
		}
		return "", false
	})
	return answer, ok
}

func (p *Printer) askYesNo(label string, defaultValue bool) (yes, ok bool) {
	yes = defaultValue
	hint := " (y/N)"
	if defaultValue {
		hint = " (Y/n)"
	}
	word := func() string {
		if yes {
			return "Yes"
		}
		return "No"
	}
	ok = p.ask(label+hint, func() []string {
		return []string{"  " + p.Paint(Accent, word()) + p.Paint(Dim, "   y/n or arrows, Enter confirms")}
	}, func(k key, c rune) (string, bool) {
		switch {
		case k == keyEnter:
			return word(), true
		case k == keyLeft || k == keyRight || k == keyUp || k == keyDown || k == keySpace:
			yes = !yes
		case c == 'y' || c == 'Y':
			yes = true
		case c == 'n' || c == 'N':
			yes = false
		}
		return "", false
	})
	return yes, ok
}

// askList picks one option, or any number of them with multi.
func (p *Printer) askList(label string, options []string, selected int, multi bool) (picked []int, ok bool) {
	checked := make([]bool, len(options))
	start := 0
	hint := "arrows move, Enter picks"
	if multi {
		hint = "Space marks, Enter confirms"
	}
	ok = p.ask(label, func() []string {
		start = max(min(start, selected), selected-maxRows+1)
		lines := []string{"  " + p.Paint(Dim, hint)}
		for i := start; i < min(len(options), start+maxRows); i++ {
			mark := ""
			if multi {
				mark = "[ ] "
				if checked[i] {
					mark = "[x] "
				}
			}
			for n, text := range wrapLine(mark+options[i], p.width()-5, 2) {
				switch {
				case i != selected:
					lines = append(lines, "    "+text)
				case n == 0:
					lines = append(lines, "  "+p.Paint(Accent, "> "+text))
				default:
					lines = append(lines, "    "+p.Paint(Accent, text))
				}
			}
		}
		if len(options) > maxRows {
			more := fmt.Sprintf("%d-%d of %d, arrows scroll", start+1, min(len(options), start+maxRows), len(options))
			lines = append(lines, "  "+p.Paint(Dim, more))
		}
		return lines
	}, func(k key, _ rune) (string, bool) {
		switch {
		case k == keyUp:
			selected = (selected - 1 + len(options)) % len(options)
		case k == keyDown:
			selected = (selected + 1) % len(options)
		case k == keySpace && multi:
			checked[selected] = !checked[selected]
		case k == keyEnter:
			if !multi {
				picked = []int{selected}
				return options[selected], true
			}
			var names []string
			for i, on := range checked {
				if on {
					picked = append(picked, i)
					names = append(names, options[i])
				}
			}
			// One marked option per line, without the padding that lines up the list.
			for i, name := range names {
				names[i] = strings.Join(strings.Fields(name), " ")
			}
			return strings.Join(names, "\n"), true
		}
		return "", false
	})
	return picked, ok
}

// clipLeft keeps the end of a typed line in view: a line that wraps would break the redraw.
func clipLeft(s string, width int) string {
	if n := utf8.RuneCountInString(s); n > width {
		return string([]rune(s)[n-width:])
	}
	return s
}

func wrap(s string, width int) []string {
	var lines []string
	line := ""
	for _, w := range strings.Fields(s) {
		if line != "" && utf8.RuneCountInString(line)+1+utf8.RuneCountInString(w) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += w
	}
	return append(lines, line)
}
