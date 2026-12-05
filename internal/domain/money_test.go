package domain

import "testing"

func TestNewMoney(t *testing.T) {
	if _, err := NewMoney(0); err == nil {
		t.Error("0 should be rejected")
	}
	if _, err := NewMoney(-5); err == nil {
		t.Error("negative should be rejected")
	}
	m, err := NewMoney(10050)
	if err != nil || m.Minor() != 10050 {
		t.Errorf("expected 10050, got %v, %v", m, err)
	}
}

func TestMoneyString(t *testing.T) {
	cases := map[Money]string{
		10050: "100.50",
		5:     "0.05",
		100:   "1.00",
		0:     "0.00",
	}
	for input, want := range cases {
		if got := input.String(); got != want {
			t.Errorf("Money(%d): want %s, got %s", input, want, got)
		}
	}
}
