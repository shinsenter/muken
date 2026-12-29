# Agent Specification

## Purpose

Let a person set up and check muken by chatting with their own AI agent, while the person makes every change on a server.

## Requirements

### Requirement: A skill for AI agents
The system SHALL print a `SKILL.md` with `render skill` that tells an agent to read and plan only, to hand every change on a server to the human, and never to read keys or secret values. The skill is advice: it cannot stop an agent that has a shell and the SSH key.

#### Scenario: Print the skill
- **WHEN** the user runs `render skill`
- **THEN** the output starts with `name` and `description`, and no file changes

#### Scenario: Real commands
- **WHEN** the skill names a muken command
- **THEN** the command exists

Tests: `TestRenderSkill`, `TestRenderSkillNamesRealCommands`

### Requirement: Write the skill after a yes
The system SHALL offer in the menu to write the skill to `.claude/skills/muken/SKILL.md` and `.agents/skills/muken/SKILL.md`, ask before each file, and keep a different existing file unless the user says yes.

#### Scenario: A file of the user
- **WHEN** a skill file has other content and the user presses Enter
- **THEN** the file is unchanged

Tests: `TestWriteSkill`

### Requirement: Never write through a link
The system SHALL refuse to write a skill file when the file or a folder on its path is a symlink, and SHALL still handle the other file.

#### Scenario: A linked folder
- **WHEN** `.claude` is a symlink to a folder outside the project
- **THEN** the command reports an error and writes nothing through the link

Tests: `TestWriteSkillRefusesLinks` (skipped on windows)

### Requirement: Start an installed agent
The system SHALL offer in the menu to start `claude` or `codex` only when it is installed, with one fixed prompt and no other argument.

#### Scenario: Not installed
- **WHEN** neither program is on the `PATH`
- **THEN** the menu offers no agent to start

Tests: `TestStartAgent` (skipped on windows)

### Requirement: Pass SIGTERM to the agent
The system SHALL send SIGTERM to the agent it started when muken gets SIGTERM.

#### Scenario: muken is stopped
- **WHEN** muken gets SIGTERM while the agent runs
- **THEN** the agent gets SIGTERM and muken ends with an error

Tests: `TestStartAgentPassesSIGTERM` (skipped on windows)
