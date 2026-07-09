package report

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// WriteTable renders r as a human-readable set of tables.
func WriteTable(w io.Writer, r Report) error {
	fmt.Fprintf(w, "skill-auditor\n")
	fmt.Fprintf(w, "  skills scanned:        %d\n", r.Summary.TotalSkills)
	fmt.Fprintf(w, "  model-invocable:       %d\n", r.Summary.ModelInvocableSkills)
	fmt.Fprintf(w, "  explicit-only:         %d\n", r.Summary.ExplicitOnlySkills)
	fmt.Fprintf(w, "  lint errors/warnings:  %d/%d\n", r.Summary.ErrorCount, r.Summary.WarningCount)
	fmt.Fprintf(w, "  candidate pairs:       %d\n\n", r.Summary.CandidatePairCount)

	if len(r.LintIssues) > 0 {
		fmt.Fprintln(w, "Lint issues:")
		tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "SEVERITY\tSKILL\tRULE\tMESSAGE")
		for _, iss := range r.LintIssues {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", iss.Severity, iss.Skill, iss.Rule, iss.Message)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		fmt.Fprintln(w)
	}

	if len(r.CandidatePairs) > 0 {
		fmt.Fprintln(w, "Candidate pairs (unconfirmed — needs semantic review):")
		tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
		fmt.Fprintln(tw, "SKILL A\tSKILL B\tSCORE")
		for _, p := range r.CandidatePairs {
			fmt.Fprintf(tw, "%s\t%s\t%.2f\n", p.SkillA, p.SkillB, p.CombinedScore)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
		fmt.Fprintln(w)
	}

	if r.VolumeAlert.Triggered {
		fmt.Fprintf(w, "Volume alert: %d model-invocable skills exceeds threshold of %d\n",
			r.VolumeAlert.ModelInvocableCount, r.VolumeAlert.Threshold)
	}

	return nil
}
