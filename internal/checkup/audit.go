package checkup

type Config struct {
	Roots []Root
	// SessionSkills, when non-nil, is the grounding list fetched by the CLI
	// (built-ins included) and is threaded straight into the report.
	SessionSkills *SessionSkills
}

// Run discovers skills under cfg.Roots and builds a Report. Returns any
// per-skill parse errors alongside the report — a malformed SKILL.md never
// aborts the scan of the rest.
func Run(cfg Config) (Report, []error) {
	skills, parseErrs := DiscoverSkills(cfg.Roots)

	roots := make([]string, len(cfg.Roots))
	for i, r := range cfg.Roots {
		roots[i] = r.Path
	}

	return Build(skills, roots, cfg.SessionSkills), parseErrs
}
