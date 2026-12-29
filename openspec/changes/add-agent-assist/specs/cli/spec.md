## ADDED Requirements

### Requirement: A skill for AI agents
The system SHALL print a `SKILL.md` with `render skill` that tells an agent to hand every change on a server to the human and never to read keys or secret values.

#### Scenario: Print the skill
- **WHEN** the user runs `render skill`
- **THEN** the output starts with `name` and `description`, and no file changes

Tests: none yet
