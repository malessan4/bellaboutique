package handlers

import "testing"

func TestValidatePasswordStrength(t *testing.T) {
	if err := ValidatePasswordStrength("BellaSegura2026!"); err != nil {
		t.Fatalf("expected strong password to pass, got %v", err)
	}

	cases := []struct {
		name string
		pwd  string
	}{
		{"too short", "Abc123!"},
		{"no uppercase", "bellasegura2026"},
		{"no lowercase", "BELLASEGURA2026"},
		{"no digit", "BellaSeguraClave"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidatePasswordStrength(tc.pwd); err == nil {
				t.Fatalf("expected password %q to fail validation", tc.pwd)
			}
		})
	}
}
