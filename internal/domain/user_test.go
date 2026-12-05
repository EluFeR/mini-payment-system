package domain

import "testing"

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  Abel@Example.COM ")
	if err != nil || got != "abel@example.com" {
		t.Errorf("unexpected result: %q, %v", got, err)
	}
	for _, bad := range []string{"", "abel", "abel@", "Abel <abel@example.com>"} {
		if _, err := NormalizeEmail(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("short"); err == nil {
		t.Error("short password should be rejected")
	}
	if err := ValidatePassword("LongEnough123"); err != nil {
		t.Errorf("good password rejected: %v", err)
	}
}
