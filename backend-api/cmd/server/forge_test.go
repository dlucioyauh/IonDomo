package main

import "testing"

func TestForgeLevelForXP(t *testing.T) {
	cases := []struct{ xp, want int }{
		{0, 1}, {99, 1}, {100, 2}, {299, 2}, {300, 3}, {600, 4},
	}
	for _, c := range cases {
		if got := forgeLevelForXP(c.xp); got != c.want {
			t.Errorf("xp=%d got=%d want=%d", c.xp, got, c.want)
		}
	}
}
