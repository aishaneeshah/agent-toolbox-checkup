package skill

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// frontmatter is the raw YAML shape of a SKILL.md's frontmatter block.
// Kept separate from Skill so default-resolution (e.g. UserInvocable's
// documented default of true) has one place to live.
type frontmatter struct {
	Name                   string         `yaml:"name"`
	Description            string         `yaml:"description"`
	Version                string         `yaml:"version"`
	License                string         `yaml:"license"`
	UserInvocable          *bool          `yaml:"user-invocable"`
	AllowedTools           []string       `yaml:"allowed-tools"`
	DisableModelInvocation bool           `yaml:"disable-model-invocation"`
	Extra                  map[string]any `yaml:",inline"`
}

// ParseFile reads and parses a SKILL.md file at path. Besides Parse's own
// error cases, it can also fail with an I/O error from os.Open (e.g. a
// permissions problem, or a file removed between directory listing and
// open) — callers that fold ParseFile/Parse errors into a single "couldn't
// parse this skill" bucket should not assume every error is a content
// problem the skill's author needs to fix.
func ParseFile(path string) (*Skill, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("skill: open %s: %w", path, err)
	}
	defer f.Close()
	return Parse(f, path)
}

// Parse reads a SKILL.md document from r. path is recorded on the resulting
// Skill (Path/Dir) and used only for error messages; it may be empty.
//
// Parse fails on a malformed frontmatter block (missing/unterminated "---"
// delimiters or invalid YAML), or on an I/O error reading r — a missing name
// or description is not among these; that's a structurally valid parse,
// left for the lint package to flag.
func Parse(r io.Reader, path string) (*Skill, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("skill: read %s: %w", path, err)
	}

	fmBlock, body, err := splitFrontmatter(raw)
	if err != nil {
		return nil, fmt.Errorf("skill: %s: %w", path, err)
	}

	var fm frontmatter
	if err := yaml.Unmarshal(fmBlock, &fm); err != nil {
		return nil, fmt.Errorf("skill: %s: invalid frontmatter YAML: %w", path, err)
	}

	userInvocable := true
	if fm.UserInvocable != nil {
		userInvocable = *fm.UserInvocable
	}

	s := &Skill{
		Name:                   fm.Name,
		Description:            fm.Description,
		Version:                fm.Version,
		License:                fm.License,
		UserInvocable:          userInvocable,
		AllowedTools:           fm.AllowedTools,
		DisableModelInvocation: fm.DisableModelInvocation,
		Extra:                  fm.Extra,
		Body:                   strings.TrimSpace(body),
		Path:                   path,
	}
	if path != "" {
		s.Dir = filepath.Dir(path)
	}
	return s, nil
}

// splitFrontmatter separates the leading "---\n...\n---\n" YAML block from
// the remaining markdown body.
func splitFrontmatter(raw []byte) (fm []byte, body string, err error) {
	sc := bufio.NewScanner(bytes.NewReader(raw))
	sc.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	if !sc.Scan() {
		return nil, "", fmt.Errorf("empty file")
	}
	if strings.TrimSpace(sc.Text()) != "---" {
		return nil, "", fmt.Errorf("missing leading frontmatter delimiter (---)")
	}

	var fmBuf bytes.Buffer
	closed := false
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			closed = true
			break
		}
		fmBuf.WriteString(line)
		fmBuf.WriteByte('\n')
	}
	if !closed {
		return nil, "", fmt.Errorf("unterminated frontmatter block (missing closing ---)")
	}
	if err := sc.Err(); err != nil {
		return nil, "", fmt.Errorf("scanning file: %w", err)
	}

	var bodyBuf bytes.Buffer
	for sc.Scan() {
		bodyBuf.WriteString(sc.Text())
		bodyBuf.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return nil, "", fmt.Errorf("scanning file: %w", err)
	}

	return fmBuf.Bytes(), bodyBuf.String(), nil
}

// WordCount returns the whitespace-delimited word count of the skill body.
func (s *Skill) WordCount() int {
	return len(strings.Fields(s.Body))
}
