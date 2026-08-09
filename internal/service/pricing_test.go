package service

import "testing"

func TestDetermineMargin(t *testing.T) {
	cases := []struct {
		available float64
		expected  float64
	}{
		{10, 0.20},
		{30, 0.15},
		{80, 0.10},
		{120, 0.05},
	}
	for _, c := range cases {
		got := determineMargin(c.available)
		if got != c.expected {
			t.Fatalf("available %v expected %v got %v", c.available, c.expected, got)
		}
	}
}

func TestCalculateCost(t *testing.T) {
	cost := CalculateCost(1000, 2000, 8000, 30)
	if cost <= 0 {
		t.Fatal("expected positive cost")
	}
}
