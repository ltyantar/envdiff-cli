package main

import (
	"strings"
	"testing"
)

func TestParseEnvLaterDuplicateWins(t *testing.T) {
	got, err := ParseEnv(strings.NewReader("A=1\nexport A=2\n"))
	if err != nil {
		t.Fatalf("ParseEnv: %v", err)
	}
	if got["A"] != "2" {
		t.Fatalf("A = %q, want 2", got["A"])
	}
}
