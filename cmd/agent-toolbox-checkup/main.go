// Command agent-toolbox-checkup audits a directory tree of Claude Code Agent
// Skills (SKILL.md files) for lint issues, lexical description overlap
// ("routing entropy" candidates), and an excessive count of concurrently
// model-invocable skills.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	root := newRootCmd(os.Stdout)
	err := root.Execute()

	var fe *findingsError
	switch {
	case err == nil:
		os.Exit(0)
	case errors.As(err, &fe):
		os.Exit(1)
	default:
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}
