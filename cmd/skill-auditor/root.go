package main

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/aishaneeshah/skill-auditor/internal/similarity"
	"github.com/aishaneeshah/skill-auditor/internal/volume"
)

// options holds every flag value. Kept as a plain struct (rather than
// package-level vars) so newRootCmd can be called repeatedly in tests
// without flag state leaking between invocations.
type options struct {
	jsonOutput      bool
	paths           []string
	projectDir      string
	homeDir         string
	threshold       float64
	volumeThreshold int
	failOn          string
}

// findingsError signals that the scan completed but produced findings at or
// above the configured --fail-on level. main() maps it to exit code 1,
// distinct from a genuine usage error (exit code 2).
type findingsError struct{ msg string }

func (e *findingsError) Error() string { return e.msg }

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
		Use:           "skill-auditor [paths...]",
		Short:         "Audit Claude Code Agent Skills for routing-entropy risk",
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
	f.Float64Var(&opts.threshold, "threshold", similarity.DefaultThreshold, "similarity score (0-1) above which a pair is flagged as a candidate")
	f.IntVar(&opts.volumeThreshold, "volume-threshold", volume.DefaultThreshold, "model-invocable skill count above which the volume alert triggers")
	f.StringVar(&opts.failOn, "fail-on", "error", "exit non-zero when findings reach this level: error, warning, or never")
}
