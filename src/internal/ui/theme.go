// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package ui

import (
	"os"
	"strconv"
)

// The colors of the console output. They are ANSI codes for Printer.Paint.
// Change a color here and it changes everywhere. MUKEN_ACCENT changes the
// accent at run time.
var (
	// Accent is a light yellow green from the 256 color palette. It marks
	// success, the active prompt, command names and section titles.
	Accent = accent(os.Getenv("MUKEN_ACCENT"))
	// Heading is the section title: the accent color in bold.
	Heading = "1;" + Accent
)

const (
	// Warning is yellow: a warning, a hint, a state that needs a look.
	Warning = "33"
	// Danger is red: an error or a service that is down.
	Danger = "31"
	// Dim is gray text: frames, dots, labels and answered prompts.
	Dim = "2"
)

// accent returns the code of a color of the 256 color palette, given as a
// number from 0 to 255. Anything else keeps the default.
func accent(n string) string {
	if _, err := strconv.ParseUint(n, 10, 8); err != nil {
		n = "154"
	}
	return "38;5;" + n
}
