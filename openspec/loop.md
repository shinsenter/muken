# Loop

How to run a change with many tasks. The state lives in `tasks.md`, not in the chat.

1. Take the first unchecked task.
2. Read only the files it names.
3. Make the smallest change that satisfies the scenario.
4. Run its check (`make t PKG=... RUN=...`).
5. Tick it, add one log line, repeat. At the end run `make check` and `make check-ci`.

The last log line starts with `Next:`.

## Stop and report when

- no task is left and the check is green;
- the same check fails 3 times, or two rounds give no diff;
- a decision is missing: a command, a flag, a dependency, a behavior;
- a task needs a real server, a cloud API, Docker, the network or a secret;
- a test would have to change to pass. Never edit a test to make it pass;
- the diff leaves the change.
