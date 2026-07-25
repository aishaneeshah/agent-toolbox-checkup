package checkup

import (
	"fmt"
	"io"
)

// WriteTable renders r as a human-readable summary.
func WriteTable(w io.Writer, r Report) error {
	fmt.Fprintf(w, "agent-toolbox-checkup\n")
	fmt.Fprintf(w, "  skills scanned:   %d\n", r.Summary.TotalSkills)
	fmt.Fprintf(w, "  model-invocable:  %d\n", r.Summary.ModelInvocableSkills)
	fmt.Fprintf(w, "  explicit-only:    %d\n", r.Summary.ExplicitOnlySkills)
	if s := r.SessionSkills; s != nil {
		if s.Available {
			fmt.Fprintf(w, "  session skills:   %d (grounding, incl. built-ins)\n", len(s.Names))
		} else {
			fmt.Fprintf(w, "  session skills:   unavailable (%s)\n", s.Error)
		}
	}
	return nil
}
