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
	// action is set for an item that is not a muken command.
	action func(*ui.Printer) error
}

// menuItems is what `muken` alone offers on a terminal, by whether muken.yaml exists.
func menuItems(configured bool) []menuItem {
	help := menuItem{label: "Help", args: []string{"help"}}
	items := []menuItem{{label: "Set up this project", args: []string{"init"}}, help}
	if configured {
		items = []menuItem{
			{label: "Status", args: []string{"status"}},
			{label: "Plan a deploy", args: []string{"deploy", "--plan"}},
			{label: "Deploy", args: []string{"deploy"}},
			{label: "Logs", args: []string{"logs"}},
			{label: "Check (doctor)", args: []string{"doctor"}},
			help,
		}
	}
	return append(items, agentItems()...)
}

// menu asks what to do and prints the command, so the next time can skip the menu.
func menu(p *ui.Printer) menuItem {
	_, err := os.Stat(config.DefaultFile)
	items := menuItems(err == nil)
	labels := make([]string, len(items))
	for i, item := range items {
		labels[i] = item.label
	}
	item := items[p.Choose("What do you want to do?", labels, 0)]
	if item.action == nil {
		p.Info("$ muken %s", strings.Join(item.args, " "))
	}
	return item
}
