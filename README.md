# skill-auditor

Audits a collection of Claude Code Agent Skills (`SKILL.md` files) for
**routing entropy**: skills with semantically similar `description` fields
make the model's choice of which to trigger a coin flip, and simply having
too many concurrently model-invocable skills makes this worse on its own —
a problem the model can't self-diagnose.

## Standalone CLI

```sh
go build -o bin/skill-auditor ./cmd/skill-auditor
./bin/skill-auditor
```

By default it looks under `<cwd>/.claude/skills` and `~/.claude/skills`.
Add more directories as positional arguments or with `--path` (repeatable)
— including a specific installed plugin's `skills/` directory, if you want
to lint one standalone.

```sh
./bin/skill-auditor ./some/other/skills --json
```

Flags:

| Flag                 | Default | Description                                                        |
| -------------------- | ------- | -------------------------------------------------------------------- |
| `--json`             | `false` | Emit machine-readable JSON instead of a table                        |
| `--path`             | —       | Extra directory to scan (repeatable)                                 |
| `--project-dir`      | cwd     | Override the project directory                                       |
| `--home-dir`         | `$HOME` | Override the user home directory                                     |
| `--volume-threshold` | `15`    | Model-invocable skill count above which the volume alert triggers    |
| `--fail-on`          | `error` | Exit non-zero at this level: `error`, `warning`, or `never`          |

Exit codes: `0` clean, `1` findings at/above `--fail-on`, `2` a usage error
(e.g. an invalid `--fail-on` value).

The CLI only does the parts that are genuinely mechanical: discovery,
frontmatter/YAML parsing, structural lint, and counting. It does **not**
attempt overlap detection — an earlier version tried a lexical (TF-IDF)
prefilter for that, but testing showed it missed genuinely duplicate skills
described in different words while flagging unrelated skills that merely
shared boilerplate phrasing. Judging whether two skills actually compete for
the same request needs to read full skill bodies and reason about intent,
which the plugin layer below does directly instead.

## As a Claude Code plugin

This repo is also a plugin: it bundles the CLI with a `/audit-skills` slash
command. Inside a live agent session, the command runs `skill-auditor --json`
for the deterministic facts (lint issues, volume count), then reads every
scanned skill's description together in a single pass and identifies which
ones plausibly compete for the same kind of request — using the agent's own
reasoning directly, no lexical prefilter, no embeddings API or extra API key
required. For each group it identifies, it reads the full bodies and renders
a real verdict (routing-risk / false-positive). It also cross-checks the
scanned skills against whatever else is already live in the agent's own
context (built-in and installed skills that have no file for the CLI to
find), since those still compete for routing even though they can't be
edited.

To try it locally, point Claude Code at this repo as a plugin directory —
during development, the pattern documented for testing Claude Code plugin
skills is:

```sh
cc --plugin-dir /path/to/skill-auditor
```

(Verify this flag against your current Claude Code version's docs — plugin
loading flags can change between releases.) Once loaded, run `/audit-skills`
in a session.

First run builds the CLI via `scripts/build.sh` (requires a Go toolchain on
PATH) and caches the binary at `bin/skill-auditor`.

## Development

```sh
go build ./...
go vet ./...
go test ./...
```
