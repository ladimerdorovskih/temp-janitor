package main

import (
	"testing"
	"time"
)

func TestParseArgsBaseBeforeFlags(t *testing.T) {
	cfg, err := parseArgs([]string{"/tmp", "--ttl", "6h", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseDir != "/tmp" {
		t.Fatalf("base: %q", cfg.BaseDir)
	}
	if cfg.TTL != 6*time.Hour {
		t.Fatalf("ttl: %s", cfg.TTL)
	}
	if !cfg.DryRun {
		t.Fatal("dry run not enabled")
	}
}

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, err := parseArgs([]string{"/tmp", "--keep", "2"}); err == nil {
		t.Fatal("expected error")
	}
}
