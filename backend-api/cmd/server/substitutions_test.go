package main

import "testing"

func TestApplySubstitutions(t *testing.T) {
	old := bibleSubstitutionsEnabled
	defer func() { bibleSubstitutionsEnabled = old }()

	bibleSubstitutionsEnabled = false
	if got := applySubstitutions("Deus é bom"); got != "Deus é bom" {
		t.Fatalf("flag off deveria ser no-op, veio %q", got)
	}

	bibleSubstitutionsEnabled = true
	if got := applySubstitutions("Deus é bom"); got != "Universo é bom" {
		t.Fatalf("esperava substituição, veio %q", got)
	}
}
