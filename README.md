# agent-toolbox-checkup

A routine checkup for your agent's toolbox, run at the point of usage.

Every skill you add can be individually well-written and highly vetted and
still hurt you in aggregate: it's the *combination* of everything the agent
can reach for that decides how well it routes, and that's a failure the model
can't self-diagnose, because each skill looks fine on its own. As the toolbox
grows you have no signal for when the mix has started to degrade. This is that
signal — a checkup you re-run as you add things, not a one-time lint of a
single skill.

Today the checkup focuses on Claude Code Agent Skills (`SKILL.md` files), on
two fronts:

- **Routing entropy** — skills whose `description` fields overlap enough that
  the model's choice of which to trigger becomes a coin flip, plus a volume
  alert for when the sheer count of concurrently model-invocable skills is high
  enough to degrade selection on its own.
- **Description optimization** — per-skill checks that keep each description
  routable: model-facing third-person voice, concrete example trigger phrases,
  and bodies small enough to disclose progressively.

The name is deliberately broader than skills — an agent's toolbox is skills,
tools, and MCP servers, and the same combination-level question applies to all
of them. Today only Claude Code Skills are audited; treat the broader name as
room to grow into, not a claim about what ships now.

## Standalone CLI

```sh
go build -o bin/agent-toolbox-checkup ./cmd/agent-toolbox-checkup
./bin/agent-toolbox-checkup
```

By default it looks under `<cwd>/.claude/skills` and `~/.claude/skills`.
Add more directories as positional arguments or with `--path` (repeatable)
— including a specific installed plugin's `skills/` directory, if you want
to lint one standalone.

```sh
./bin/agent-toolbox-checkup ./some/other/skills --json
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
frontmatter/YAML parsing, description-quality and structural lint, and
counting. It does **not** attempt overlap detection — an earlier version
tried a lexical (TF-IDF) prefilter for that, but testing showed it missed
genuinely duplicate skills described in different words while flagging
unrelated skills that merely shared boilerplate phrasing. Judging whether
two skills actually compete for the same request needs to read full skill
bodies and reason about intent, which the plugin layer below does directly
instead.

## As a Claude Code plugin

This repo is also a plugin: it bundles the CLI with a `/audit-skills` slash
command. Inside a live agent session, the command runs `agent-toolbox-checkup --json`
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
cc --plugin-dir /path/to/agent-toolbox-checkup
```

(Verify this flag against your current Claude Code version's docs — plugin
loading flags can change between releases.) Once loaded, run `/audit-skills`
in a session.

First run builds the CLI via `scripts/build.sh` (requires a Go toolchain on
PATH) and caches the binary at `bin/agent-toolbox-checkup`.

## Development

```sh
go build ./...
go vet ./...
go test ./...
```
