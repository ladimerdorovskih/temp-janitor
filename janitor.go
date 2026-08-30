package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Entry is a directory selected for removal.
type Entry struct {
	Path    string
	ModTime time.Time
}

// Options controls a cleanup scan.
type Options struct {
	BaseDir string
	TTL     time.Duration
	Now     time.Time
}

// Plan returns immediate child directories under BaseDir whose modification
// time is older than TTL. Symlinks and regular files are ignored.
func Plan(opts Options) ([]Entry, error) {
	if opts.TTL <= 0 {
		return nil, errors.New("ttl must be positive")
	}
	base := filepath.Clean(opts.BaseDir)
	if base == "." || base == string(filepath.Separator) {
		return nil, errors.New("refusing to scan root")
	}
	info, err := os.Stat(base)
	if err != nil {
		return nil, fmt.Errorf("stat base: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("base is not a directory: %s", base)
	}
	children, err := os.ReadDir(base)
	if err != nil {
		return nil, fmt.Errorf("read base: %w", err)
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	cutoff := now.Add(-opts.TTL)
	stale := make([]Entry, 0, len(children))
	for _, child := range children {
		if !child.IsDir() {
			continue
		}
		path := filepath.Join(base, child.Name())
		childInfo, err := os.Lstat(path)
		if err != nil {
			return nil, fmt.Errorf("stat child: %w", err)
		}
		if childInfo.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if childInfo.ModTime().Before(cutoff) {
			stale = append(stale, Entry{Path: path, ModTime: childInfo.ModTime()})
		}
	}
	sort.Slice(stale, func(i, j int) bool {
		return stale[i].Path < stale[j].Path
	})
	return stale, nil
}

// Remove deletes the provided entries and returns the number removed.
func Remove(entries []Entry) (int, error) {
	removed := 0
	for _, entry := range entries {
		if err := os.RemoveAll(entry.Path); err != nil {
			return removed, fmt.Errorf("remove %s: %w", entry.Path, err)
		}
		removed++
	}
	return removed, nil
}
