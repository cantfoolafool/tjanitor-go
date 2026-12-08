package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRunRemovesDirectoryAtExactTTL(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "edge")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	mod := now.Add(-24 * time.Hour)
	if err := os.Chtimes(dir, mod, mod); err != nil {
		t.Fatal(err)
	}
	janitor := NewJanitor(root, 24*time.Hour, false)
	janitor.Now = func() time.Time { return now }
	report := janitor.Run()
	if len(report.Candidates) != 1 {
		t.Fatalf("expected one candidate, got %d", len(report.Candidates))
	}
	if report.Removed != 1 {
		t.Fatalf("expected one removal, got %d", report.Removed)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("directory should be removed: %v", err)
	}
}
