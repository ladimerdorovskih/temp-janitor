package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustMkdir(t *testing.T, path string, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestPlan(t *testing.T) {
	now := time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		ttl     time.Duration
		setup   func(t *testing.T, base string)
		want    []string
		wantErr bool
	}{
		{
			name: "selects stale directories only",
			ttl:  24 * time.Hour,
			setup: func(t *testing.T, base string) {
				mustMkdir(t, filepath.Join(base, "old"), now.Add(-48*time.Hour))
				mustMkdir(t, filepath.Join(base, "fresh"), now.Add(-2*time.Hour))
				mustMkdir(t, filepath.Join(base, "nested", "child"), now.Add(-72*time.Hour))
				if err := os.WriteFile(filepath.Join(base, "file.txt"), []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"old"},
		},
		{
			name: "skips symlinked directories",
			ttl:  time.Hour,
			setup: func(t *testing.T, base string) {
				target := filepath.Join(base, "target")
				mustMkdir(t, target, now.Add(-48*time.Hour))
				if err := os.Symlink(target, filepath.Join(base, "link")); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			},
			want: []string{"target"},
		},
		{
			name:    "rejects zero ttl",
			ttl:     0,
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := t.TempDir()
			if tc.setup != nil {
				tc.setup(t, base)
			}
			entries, err := Plan(Options{BaseDir: base, TTL: tc.ttl, Now: now})
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(entries))
			for _, entry := range entries {
				got = append(got, filepath.Base(entry.Path))
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

func TestRunDryRun(t *testing.T) {
	base := t.TempDir()
	now := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)
	mustMkdir(t, filepath.Join(base, "old"), now.Add(-48*time.Hour))
	var out bytes.Buffer
	if err := run([]string{base, "--ttl", "24h", "--dry-run"}, &out, now); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "would remove") {
		t.Fatalf("missing dry-run marker: %q", text)
	}
	if !strings.Contains(text, "1 candidate(s)") {
		t.Fatalf("missing candidate count: %q", text)
	}
	if _, err := os.Stat(filepath.Join(base, "old")); err != nil {
		t.Fatalf("dry run removed directory: %v", err)
	}
}
