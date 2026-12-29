# OpenSpec workflow

`specs/` says what muken does. `changes/` says what it will do next. Code follows the specs.

## When to write a change

Write one for a new command, flag or `muken.yaml` key, a removal, a new dependency, a new server-side effect, or anything that can interrupt a running app. Skip it for a bug fix that restores a spec, docs, tests and renames. Unsure? Write it.

## Steps

1. Read `project.md`, the spec, and `ls openspec/changes`.
2. Create `changes/<verb-name>/` with `proposal.md` (why, what, **BREAKING** marks) and `tasks.md`. Add `design.md` only for a hard choice.
3. Stop. Wait for a clear GO.
4. Do the tasks in order, following `loop.md`.
5. Put the new behavior into `specs/`, then delete the change folder. Git keeps the history.

## Spec format

```markdown
### Requirement: <name>
The system SHALL <behavior a user or a test can observe>.

#### Scenario: <name>
- **WHEN** <condition>
- **THEN** <result>

Tests: `TestName`
```

Every requirement has a `SHALL`, a scenario and a `Tests:` line. Use real test names, or `Tests: none yet`.
