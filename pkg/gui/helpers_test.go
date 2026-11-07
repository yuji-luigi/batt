package gui

import "testing"

func TestFormatSleepDisabled(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{"disabled", "System-wide power settings:\n SleepDisabled\t\t1\nCurrently in use:\n sleep 1\n", "Sleep: disabled (SleepDisabled 1)"},
		{"enabled", " SleepDisabled\t\t0\n", "Sleep: ENABLED, lid close sleeps (SleepDisabled 0)"},
		{"missing", "Currently in use:\n sleep 1\n", "Sleep: unknown"},
		{"pmset failed", "", "Sleep: unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatSleepDisabled(tt.output); got != tt.want {
				t.Errorf("formatSleepDisabled() = %q, want %q", got, tt.want)
			}
		})
	}
}
