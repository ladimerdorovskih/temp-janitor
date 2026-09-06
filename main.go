package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	BaseDir string
	TTL     time.Duration
	DryRun  bool
}

func parseArgs(args []string) (config, error) {
	cfg := config{TTL: 24 * time.Hour}
	base := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--dry-run":
			cfg.DryRun = true
		case arg == "--ttl":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("--ttl needs a value")
			}
			ttl, err := time.ParseDuration(args[i])
			if err != nil {
				return cfg, fmt.Errorf("invalid ttl: %w", err)
			}
			cfg.TTL = ttl
		case strings.HasPrefix(arg, "--ttl="):
			ttl, err := time.ParseDuration(strings.TrimPrefix(arg, "--ttl="))
			if err != nil {
				return cfg, fmt.Errorf("invalid ttl: %w", err)
			}
			cfg.TTL = ttl
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag: %s", arg)
		default:
			if base != "" {
				return cfg, fmt.Errorf("expected exactly one base directory")
			}
			base = arg
		}
	}
	if base == "" {
		return cfg, fmt.Errorf("expected exactly one base directory")
	}
	if cfg.TTL <= 0 {
		return cfg, fmt.Errorf("ttl must be positive")
	}
	cfg.BaseDir = filepath.Clean(base)
	return cfg, nil
}

func run(args []string, stdout io.Writer, now time.Time) error {
	cfg, err := parseArgs(args)
	if err != nil {
		return err
	}
	entries, err := Plan(Options{BaseDir: cfg.BaseDir, TTL: cfg.TTL, Now: now})
	if err != nil {
		return err
	}
	for _, entry := range entries {
		verb := "remove"
		if cfg.DryRun {
			verb = "would remove"
		}
		fmt.Fprintf(stdout, "%s %s (modified %s)\n", verb, entry.Path, entry.ModTime.Format(time.RFC3339))
	}
	if cfg.DryRun {
		fmt.Fprintf(stdout, "%d candidate(s)\n", len(entries))
		return nil
	}
	removed, err := Remove(entries)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%d removed\n", removed)
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "tjanitor:", err)
		os.Exit(1)
	}
}
