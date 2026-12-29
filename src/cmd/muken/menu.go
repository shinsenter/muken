// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"strings"

	"github.com/shinsenter/muken/internal/config"
	"github.com/shinsenter/muken/internal/ui"
)

type menuItem struct {
	label string
	args  []string
}

// menuItems is what `muken` alone offers on a terminal, by whether muken.yaml exists.
func menuItems(configured bool) []menuItem {
	help := menuItem{"Help", []string{"help"}}
	if !configured {
		return []menuItem{{"Set up this project", []string{"init"}}, help}
	}
	return []menuItem{
		{"Status", []string{"status"}},
		{"Plan a deploy", []string{"deploy", "--plan"}},
		{"Deploy", []string{"deploy"}},
		{"Logs", []string{"logs"}},
		{"Check (doctor)", []string{"doctor"}},
		help,
	}
}

// menu asks what to do and prints the command, so the next time can skip the menu.
func menu(p *ui.Printer) []string {
	_, err := os.Stat(config.DefaultFile)
	items := menuItems(err == nil)
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
	}
	args := items[p.Choose("What do you want to do?", labels, 0)].args
	p.Info("$ muken %s", strings.Join(args, " "))
	return args
}
