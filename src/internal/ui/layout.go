// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ansiCodes = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")

func visibleLen(s string) int { return utf8.RuneCountInString(ansiCodes.ReplaceAllString(s, "")) }

func (p *Printer) Section(title string) {
	p.endStep(true)
	title = p.fold("  "+title, 2)[2:]
	last := title[strings.LastIndex(title, "\n")+1:]
	dots := strings.Repeat(".", max(2, p.width()-6-visibleLen(last)))
	fmt.Fprintf(p.Out, "\n  %s %s\n", p.Paint(Heading, title), p.Paint(Dim, dots))
}

func (p *Printer) Row(label, value string) {
	p.endStep(true)
	// A value too long for the dotted row goes under its label.
	if p.columns() > 0 && visibleLen(label)+visibleLen(value)+6 > p.width() {
		fmt.Fprintf(p.Out, "  %s\n%s\n", label, p.fold("    "+value, 4))
		return
	}
	dots := strings.Repeat(".", max(2, p.width()-6-visibleLen(label)-visibleLen(value)))
	fmt.Fprintf(p.Out, "  %s %s %s\n", label, p.Paint(Dim, dots), value)
}

func (p *Printer) Check(label, value string) { p.Row(label, p.Paint(Accent, value)) }

func (p *Printer) List(items [][2]string) { p.ListWidth(0, items) }

// ListWidth is List with a minimum width for the name column. Several lists
// that use the same width line up with each other.
func (p *Printer) ListWidth(width int, items [][2]string) {
	p.endStep(true)
	longest := width
	for _, item := range items {
		longest = max(longest, visibleLen(item[0]))
	}
	for _, item := range items {
		pad := strings.Repeat(" ", longest-visibleLen(item[0]))
		line := "  " + p.Paint(Accent, item[0]) + pad + "  " + item[1]
		fmt.Fprintln(p.Out, p.fold(line, longest+4))
	}
}
