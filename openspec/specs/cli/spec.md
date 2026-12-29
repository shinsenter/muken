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

### Requirement: Questions on a terminal
The system SHALL let the user pick with the arrow keys on a capable terminal, and SHALL ask with plain and numbered lines where raw mode or ANSI is missing, such as with `TERM=dumb`.

#### Scenario: Pick
- **WHEN** the user moves with the arrows and presses Enter, or types `2` or `1,3` on a plain line
- **THEN** those choices are taken

#### Scenario: Cancel
- **WHEN** the user presses Ctrl+C, Ctrl+D or Esc, or sends SIGINT or SIGTERM, at a question
- **THEN** the command ends with exit code 130, takes no default and restores the terminal

#### Scenario: A hidden value
- **WHEN** `secrets set KEY` asks on a terminal
- **THEN** what the user types is not shown

#### Scenario: No terminal
- **WHEN** the input is not a terminal
- **THEN** the default is taken and nothing waits

Tests: `TestKeysOnATerminal`, `TestPickFromANumberedList`, `TestPromptsReadOneLine`, `TestPromptEndsOnSignalAndEndOfInput`, `TestPromptsReturnDefaultsWithoutATerminal`, `TestDevNullAndPipesAreNotTerminals`

### Requirement: Check each answer
The system SHALL check the app name, domains, email and host that `init` asks for, say why an answer is wrong and ask again.

#### Scenario: A wrong domain
- **WHEN** the user types `example,com`
- **THEN** muken says why and asks again

Tests: `TestInitChecksEachAnswer`, `TestKeysOnATerminal`

### Requirement: A menu without arguments
The system SHALL show a menu when `muken` runs without arguments on a terminal, print the command it picks, and print the help otherwise.

#### Scenario: In a script
- **WHEN** `muken` runs without a terminal
- **THEN** it prints the help and exits 0

Tests: `TestMenu`

### Requirement: Readable progress
The system SHALL number the deploy steps on a terminal, never mark a failed step as done, and print no escape code without a color terminal.

#### Scenario: CI
- **WHEN** the output is not a terminal
- **THEN** each step is one plain line without a number

Tests: `TestPhasesAreNumberedOnATerminalOnly`, `TestFailedStepNeverShowsSuccess`, `TestPlainOutputHasNoEscapeCodesOrSpinner`, `TestSpinnerLineFitsTheTerminal`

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

### Requirement: Render two files
The system SHALL print a GitHub Actions workflow with `render ci` and an agent skill with `render skill`, and no other output kind.

#### Scenario: Kubernetes
- **WHEN** the user runs `render k8s`
- **THEN** it fails and says to use `ci` or `skill`

Tests: `TestRenderCIPrintsTheWorkflow`, `TestRenderOnlyKnowsCI`

### Requirement: Small static binaries for many platforms
The system SHALL ship muken as a static binary (no CGO, stripped) for linux, darwin and windows on amd64 and arm64, and for linux on arm (32-bit).

#### Scenario: A release build
- **WHEN** `make dist` runs
- **THEN** it builds all seven binaries with `CGO_ENABLED=0`, and the windows ones end in `.exe`

Tests: `TestDistBuildsSevenPlatforms`

### Requirement: The accent color can be changed
`MUKEN_ACCENT` SHALL set the accent to a color of the 256 color palette. Any other value SHALL keep the default.

#### Scenario: A value that is not a color
- **WHEN** `MUKEN_ACCENT` is `red`
- **THEN** the default accent is used

Tests: `TestAccentFromEnv`
