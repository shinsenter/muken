# CLI Specification

## Purpose

One small binary with few commands that fail early and say why.

## Requirements

### Requirement: Few commands
The system SHALL offer `init`, `server`, `up`, `doctor`, `deploy`, `rollback`, `scale`, `maintenance`, `status`, `logs`, `exec`, `ssh`, `unlock`, `secrets`, `dns`, `render` and `version`, and `help`.

#### Scenario: A removed command
- **WHEN** the user runs `muken serve` or `muken agent`
- **THEN** it fails with "unknown command"

#### Scenario: Help of a command
- **WHEN** the user runs `help deploy` or `deploy -h`
- **THEN** it prints the flags of `deploy`

Tests: `TestRemovedCommandsAreUnknown`, `TestDocumentedCommandsParse`, `TestHelpOfACommand`

### Requirement: Refuse arguments it does not use
The system SHALL exit non-zero on an extra or bad argument, before it connects to anything.

#### Scenario: An extra argument
- **WHEN** the user runs `deploy extra --plan` or `secrets list --reveal`
- **THEN** the command fails and nothing is deployed or printed

#### Scenario: A flag after a subcommand
- **WHEN** the user runs `server create --name a`
- **THEN** the flag is read

#### Scenario: A bad value
- **WHEN** an argument is an unknown flag, or `init --host` has spaces
- **THEN** the command fails once and writes nothing

Tests: `TestExtraArgumentsAreRefused`, `TestUnknownFlagIsReportedOnce`, `TestFlagsAfterASubcommand`, `TestInitRefusesAHostWithSpaces`

### Requirement: Never store an empty secret by accident
The system SHALL fail `secrets set KEY` when stdin is empty. `KEY=` stores an empty value.

#### Scenario: Nothing on stdin
- **WHEN** the user runs `secrets set KEY </dev/null`
- **THEN** the command fails and the secrets file is unchanged

Tests: `TestSecretsSetRefusesEmptyStdin`

### Requirement: Questions are plain lines
The system SHALL ask each question as text and read one line, with choices as a numbered list.

#### Scenario: Pick from a list
- **WHEN** the user types `2`, or `1,3` where several are allowed
- **THEN** those choices are taken

#### Scenario: Cancel
- **WHEN** the user presses Ctrl+C or Ctrl+D, or sends SIGTERM, at a question
- **THEN** the command ends at once with exit code 130 and takes no default

#### Scenario: No terminal
- **WHEN** the input is not a terminal
- **THEN** the default is taken and nothing waits

Tests: `TestPickFromANumberedList`, `TestPromptsReadOneLine`, `TestPromptEndsOnSignalAndEndOfInput` (skipped on windows), `TestPromptsReturnDefaultsWithoutATerminal`, `TestDevNullAndPipesAreNotTerminals`

### Requirement: Read `muken.yaml` strictly
The system SHALL reject an unknown key, and SHALL still load a file written by an older muken.

#### Scenario: A typo
- **WHEN** the file has an unknown key
- **THEN** the command fails before it connects

#### Scenario: An old `agent` block
- **WHEN** the file has `agent:`
- **THEN** it loads, and muken warns that `agent` is ignored

Tests: `TestParseRejectsUnknownKey`, `TestOldAgentBlockLoadsWithAWarning`

### Requirement: Servers at two providers
The system SHALL create and delete servers at DigitalOcean and Hetzner only.

#### Scenario: Another provider
- **WHEN** the user runs `server create --provider aws`
- **THEN** it fails and names `digitalocean` and `hetzner`

Tests: `TestDigitalOceanCreate`, `TestHetznerCreate`, `TestNew`

### Requirement: Render the CI workflow
The system SHALL print a GitHub Actions workflow with `render ci`, and no other output kind.

#### Scenario: Kubernetes
- **WHEN** the user runs `render k8s`
- **THEN** it fails and says to use `ci`

Tests: `TestRenderCIPrintsTheWorkflow`, `TestRenderOnlyKnowsCI`

### Requirement: Small static binaries for many platforms
The system SHALL ship muken as a static binary (no CGO, stripped) for linux, darwin and windows on amd64 and arm64, and for linux on arm (32-bit).

#### Scenario: A release build
- **WHEN** `make dist` runs
- **THEN** it builds all seven binaries with `CGO_ENABLED=0`, and the windows ones end in `.exe`

Tests: `TestDistBuildsSevenPlatforms`
