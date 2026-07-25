package main

import (
	"io"

	"github.com/spf13/cobra"
)

// options holds every flag value. Kept as a plain struct (rather than
// package-level vars) so newRootCmd can be called repeatedly in tests
// without flag state leaking between invocations.
type options struct {
	jsonOutput    bool
	paths         []string
	projectDir    string
	homeDir       string
	sessionSkills bool
}

// newRootCmd builds the CLI. There is deliberately only one command: an
// earlier version registered a "scan" child alongside the root command
// (both running identical logic), but cobra's default Args validator
// rejects positional arguments on a parent command once it has children,
// so root's documented "[paths...]" usage silently never worked — and any
// path literally named "scan" collided with the subcommand name besides.
// A single command with Args: cobra.ArbitraryArgs sidesteps both problems.
func newRootCmd(out io.Writer) *cobra.Command {
	opts := &options{}

	root := &cobra.Command{
		Use:           "agent-toolbox-checkup [paths...]",
		Short:         "Inventory Claude Code Agent Skills for routing-entropy analysis",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScan(opts, args, out)
		},
	}
	registerScanFlags(root, opts)

	return root
}

func registerScanFlags(cmd *cobra.Command, opts *options) {
	f := cmd.Flags()
	f.BoolVar(&opts.jsonOutput, "json", false, "output machine-readable JSON instead of a table")
	f.StringArrayVar(&opts.paths, "path", nil, "extra directory to scan for skills (repeatable)")
	f.StringVar(&opts.projectDir, "project-dir", "", "override the project directory (default: current directory)")
	f.StringVar(&opts.homeDir, "home-dir", "", "override the user home directory (default: $HOME)")
	f.BoolVar(&opts.sessionSkills, "session-skills", false, "also fetch the full skill set of a live Claude Code session (built-ins included) via a headless `claude` probe, as a grounding list (requires the claude CLI on PATH)")
}
