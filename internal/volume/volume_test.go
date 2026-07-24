package volume

import (
	"fmt"
	"testing"

	"github.com/aishaneeshah/agent-toolbox-checkup/internal/skill"
)

func invocableSkills(n int) []*skill.Skill {
	out := make([]*skill.Skill, n)
	for i := range out {
		out[i] = &skill.Skill{Name: fmt.Sprintf("skill-%d", i), Description: "a routable skill"}
	}
	return out
}

func TestEvaluate_ThresholdFlipsExactlyAtThresholdPlusOne(t *testing.T) {
	tests := []struct {
		count     int
		threshold int
		triggered bool
	}{
		{count: 15, threshold: 15, triggered: false},
		{count: 16, threshold: 15, triggered: true},
		{count: 1, threshold: 15, triggered: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("count=%d/threshold=%d", tt.count, tt.threshold), func(t *testing.T) {
			alert := Evaluate(invocableSkills(tt.count), tt.threshold)
			if alert.Triggered != tt.triggered {
				t.Errorf("Triggered = %v, want %v (count=%d, threshold=%d)", alert.Triggered, tt.triggered, tt.count, tt.threshold)
			}
			if alert.ModelInvocableCount != tt.count {
				t.Errorf("ModelInvocableCount = %d, want %d", alert.ModelInvocableCount, tt.count)
			}
		})
	}
}

func TestEvaluate_DisabledSkillsExcludedAndReportedSeparately(t *testing.T) {
	skills := invocableSkills(3)
	skills = append(skills,
		&skill.Skill{Name: "explicit-a", Description: "gated", DisableModelInvocation: true},
		&skill.Skill{Name: "explicit-b", Description: "gated", DisableModelInvocation: true},
	)

	alert := Evaluate(skills, DefaultThreshold)

	if alert.ModelInvocableCount != 3 {
		t.Errorf("ModelInvocableCount = %d, want 3 (explicit-only skills excluded)", alert.ModelInvocableCount)
	}
	if alert.ExplicitOnlyCount != 2 {
		t.Errorf("ExplicitOnlyCount = %d, want 2", alert.ExplicitOnlyCount)
	}
	want := map[string]bool{"explicit-a": true, "explicit-b": true}
	if len(alert.ExplicitOnlySkills) != 2 || !want[alert.ExplicitOnlySkills[0]] || !want[alert.ExplicitOnlySkills[1]] {
		t.Errorf("ExplicitOnlySkills = %v, want %v", alert.ExplicitOnlySkills, want)
	}
}

func TestEvaluate_UnroutableSkillCountsAsExplicitOnlyNotModelInvocable(t *testing.T) {
	skills := invocableSkills(3)
	skills = append(skills, &skill.Skill{Name: "no-description"}) // empty description, not gated

	alert := Evaluate(skills, DefaultThreshold)

	if alert.ModelInvocableCount != 3 {
		t.Errorf("ModelInvocableCount = %d, want 3 (skill with no description can't be routed to, regardless of the gate flag)", alert.ModelInvocableCount)
	}
	if alert.ExplicitOnlyCount != 1 || alert.ExplicitOnlySkills[0] != "no-description" {
		t.Errorf("ExplicitOnlySkills = %v, want [no-description]", alert.ExplicitOnlySkills)
	}
	if alert.ModelInvocableCount+alert.ExplicitOnlyCount != len(skills) {
		t.Errorf("ModelInvocableCount(%d) + ExplicitOnlyCount(%d) != total skills(%d)", alert.ModelInvocableCount, alert.ExplicitOnlyCount, len(skills))
	}
}
