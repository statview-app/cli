package cmd

import (
	"strings"
	"testing"
)

func TestNormaliseTags(t *testing.T) {
	got, err := normaliseTags([]string{" deploy ", "", "backend"})
	if err != nil {
		t.Fatalf("normaliseTags() error = %v", err)
	}
	if len(got) != 2 || got[0] != "deploy" || got[1] != "backend" {
		t.Errorf("normaliseTags() = %#v, want [deploy backend]", got)
	}
}

func TestNormaliseTagsRejectsTooLong(t *testing.T) {
	if _, err := normaliseTags([]string{strings.Repeat("x", 51)}); err == nil {
		t.Fatal("expected error for tag longer than 50 characters, got nil")
	}
}

func TestNormaliseTagsRejectsTooMany(t *testing.T) {
	raw := make([]string, 11)
	for i := range raw {
		raw[i] = "t"
	}
	if _, err := normaliseTags(raw); err == nil {
		t.Fatal("expected error for more than 10 tags, got nil")
	}
}
