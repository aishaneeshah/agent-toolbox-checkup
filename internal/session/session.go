// Package session fetches the set of skills loaded in a live Claude Code
// session — including built-ins that have no file on disk — by running the
// `claude` CLI in headless mode and reading the skill list from its init
// event.
//
// This is a deterministic, factual lookup, not a judgment: it answers "which
// skills are competing for routing this session", which the on-disk file scan
// alone cannot see (built-ins are compiled into Claude Code, not stored as
// SKILL.md files). It is names only — it says which skills exist, not what
// each one does.
package session

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
)

// ErrClaudeNotFound means the `claude` CLI isn't on PATH, so the session skill
// list can't be fetched. Callers treat the grounding list as optional and
// degrade rather than failing the whole scan.
var ErrClaudeNotFound = errors.New("session: claude CLI not found on PATH")

// initMessage is the subset of Claude Code's headless stream-json "init"
// system message we care about. The init event carries the full skill set
// (built-ins + user + plugin skills) loaded for the session.
type initMessage struct {
	Type    string   `json:"type"`
	Subtype string   `json:"subtype"`
	Skills  []string `json:"skills"`
}

// parseInitSkills extracts the skill names from a single stream-json init
// line, erroring if the line isn't a well-formed init message.
func parseInitSkills(line []byte) ([]string, error) {
	var m initMessage
	if err := json.Unmarshal(line, &m); err != nil {
		return nil, fmt.Errorf("session: parsing init line: %w", err)
	}
	if m.Type != "system" || m.Subtype != "init" {
		return nil, fmt.Errorf("session: first output line was type=%q subtype=%q, want system/init", m.Type, m.Subtype)
	}
	return m.Skills, nil
}

// Fetch runs `claude` headless and returns the skill names loaded in the
// resulting session. It reads only the init event (the first output line) and
// then kills the subprocess, so no model turn is generated: the init event is
// emitted at session start, before any generation, so this returns in a
// fraction of a second and incurs no completion. ctx bounds the whole call.
//
// The session is loaded at full fidelity (no --bare) on purpose — --bare skips
// the user's own skills, and the grounding list is meant to be the complete
// competing pool. A consequence is that this starts a real, short-lived
// headless session in the current directory, so any SessionStart hooks fire.
func Fetch(ctx context.Context) ([]string, error) {
	if _, err := exec.LookPath("claude"); err != nil {
		return nil, ErrClaudeNotFound
	}

	// A prompt arg is required so `claude` doesn't block reading stdin; its
	// content is irrelevant because the process is killed before it generates.
	cmd := exec.CommandContext(ctx, "claude", "-p",
		"--output-format", "stream-json", "--verbose", "--max-turns", "1", "x")

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("session: stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("session: starting claude: %w", err)
	}
	// We intentionally read only the init line and kill the process, so Wait
	// returns a "killed" error that is expected and ignored.
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	line, err := bufio.NewReader(stdout).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("session: claude timed out before emitting its init event: %w", ctx.Err())
		}
		return nil, fmt.Errorf("session: reading claude output: %w (stderr: %s)", err, bytes.TrimSpace(stderr.Bytes()))
	}

	return parseInitSkills(line)
}
