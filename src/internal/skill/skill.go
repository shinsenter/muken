// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

// Package skill holds the text that tells an AI agent how to use muken.
package skill

import _ "embed" // for SKILL.md

// Text is the SKILL.md for Claude Code and Codex. It is fixed: nothing from the project goes in it.
//
//go:embed SKILL.md
var Text string

// Paths are where Claude Code and Codex read the skills of a project.
var Paths = []string{".claude/skills/muken/SKILL.md", ".agents/skills/muken/SKILL.md"}

// Prompt is the first message to an agent that muken starts. It repeats the main rules,
// for a project without the skill files. Keep it free of quotes and shell characters:
// on Windows the agent can be a .cmd file.
const Prompt = "Use the muken skill to help me with this project. Only read and plan. " +
	"Print every command that changes the server and let me run it. Never read .muken, .env or key files."
