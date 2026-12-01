package main

import (
	"os"
	"regexp"
	"strings"
)

// bibleSubstitutionsEnabled controla a troca de termos via env.
// BIBLE_SUBSTITUTIONS_ENABLED=true liga; qualquer outro valor (ou vazio) desliga.
var bibleSubstitutionsEnabled = strings.EqualFold(
	strings.TrimSpace(os.Getenv("BIBLE_SUBSTITUTIONS_ENABLED")), "true",
)

type substitutionRule struct {
	pattern *regexp.Regexp
	repl    string
}

// Ajuste os pares conforme a regra do produto.
// \b garante palavra inteira; (?i) torna case-insensitive.
var substitutionRules = []substitutionRule{
	{regexp.MustCompile(`(?i)\bdeus\b`), "Universo"},
	{regexp.MustCompile(`(?i)\bbíblia\b`), "história"},
	{regexp.MustCompile(`(?i)\bbiblia\b`), "história"},
}

// applySubstitutions devolve o texto inalterado quando a flag está desligada.
func applySubstitutions(text string) string {
	if !bibleSubstitutionsEnabled || text == "" {
		return text
	}
	for _, r := range substitutionRules {
		text = r.pattern.ReplaceAllString(text, r.repl)
	}
	return text
}
