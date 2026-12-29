// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

// Text wraps between words on a terminal. Without one it is left as it is, so logs and
// pipes do not change.

import (
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

// columns is the real width of the terminal, or 0 when the output is not one.
func (p *Printer) columns() int {
	if p.cols > 0 {
		return p.cols
	}
	if f, ok := p.Out.(*os.File); ok {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil {
			return w
		}
	}
	return 0
}

// width is the line width for sections, rows and prompts. It follows the
// terminal, between 40 and 100 columns, and is 80 when output is not a terminal.
func (p *Printer) width() int {
	w := p.columns()
	if w == 0 {
		return 80
	}
	return min(max(w, 40), 100)
}

// fold wraps each line of text for the terminal. indent is the margin of the continuation
// lines; below zero it follows the margin of the line itself.
func (p *Printer) fold(text string, indent int) string {
	if p.columns() == 0 {
		return text
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		margin := indent
		if margin < 0 {
			margin = len(line) - len(strings.TrimLeft(line, " ")) + 2
		}
		out = append(out, wrapLine(line, p.width()-1, margin)...)
	}
	return strings.Join(out, "\n")
}

// wrapLine breaks one line at spaces and keeps the spacing inside each part. A word longer
// than the width stays whole, so a command or a URL can still be copied.
func wrapLine(line string, width, margin int) []string {
	var lines []string
	for visibleLen(line) > width {
		lead := len(line) - len(strings.TrimLeft(line, " "))
		cut, seen, escape := -1, 0, false
		for i, r := range line {
			if r == 0x1b {
				escape = true
			}
			if !escape && r == ' ' && i > lead {
				cut = i
				if seen >= width {
					break
				}
			}
			if !escape {
				if seen++; seen > width && cut > 0 {
					break
				}
			} else if r >= '@' && r <= '~' && r != '[' {
				escape = false
			}
		}
		if cut < 0 {
			break
		}
		lines = append(lines, strings.TrimRight(line[:cut], " "))
		line = strings.Repeat(" ", margin) + strings.TrimLeft(line[cut:], " ")
	}
	return append(lines, line)
}

// truncate cuts s to width characters and marks the cut.
func truncate(s string, width int) string {
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	return string([]rune(s)[:max(0, width-1)]) + "…"
}
