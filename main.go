// Command agent-toolbox-checkup discovers a directory tree of Claude Code
// Agent Skills (SKILL.md files) and emits a mechanical inventory of them.
// The judgment about which skills overlap enough to compete for the same
// request (routing entropy) is made by the agent in the plugin layer, not
// here.
package main

import (
	"fmt"
	"os"
)

func main() {
	root := newRootCmd(os.Stdout)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
}
