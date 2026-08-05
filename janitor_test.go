package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseArgsTTLAfterRoot(t *testing.T) {
	cfg, err := parseArgs([]string{"/tmp", "--ttl", "12h", "--dry-run", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Root != "/tmp" {
		t.Fatalf("root = %q", cfg.Root)
	}
	if cfg.TTL != 12*time.Hour {
		t.Fatalf("ttl = %s", cfg.TTL)
	}
	if !cfg.DryRun || !cfg.JSON {
		t.Fatal("expected dry-run and json flags")
	}
}

func TestParseArgsRejectsBadTTL(t *testing.T) {
	if _, err := parseArgs([]string{"/tmp", "--ttl", "soon"}); err == nil {
		t.Fatal("expected invalid duration error")
	}
	if _, err := parseArgs([]string{"/tmp", "--ttl", "0s"}); err == nil {
		t.Fatal("expected non-positive ttl error")
	}
}

func TestParseArgsRequiresRoot(t *testing.T) {
	if _, err := parseArgs([]string{"--dry-run"}); err == nil {
		t.Fatal("expected root error")
	}
}

func TestRunRemovesStaleDirectories(t *testing.T) {
	root := t.TempDir()
	stale := filepath.Join(root, "stale")
	fresh := filepath.Join(root, "fresh")
	file := filepath.Join(root, "notes.txt")
	if err := os.Mkdir(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(fresh, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(stale, now.Add(-48*time.Hour), now.Add(-48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(fresh, now.Add(-2*time.Hour), now.Add(-2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	janitor := NewJanitor(root, 24*time.Hour, false)
	janitor.Now = func() time.Time { return now }
	report := janitor.Run()
	if report.Scanned != 3 || report.Removed != 1 || report.Skipped != 2 {
		t.Fatalf("unexpected counts: %+v", report)
	}
	if len(report.Candidates) != 1 || report.Candidates[0].Name != "stale" {
		t.Fatalf("unexpected candidates: %+v", report.Candidates)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale directory still exists: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("fresh directory missing: %v", err)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("file missing: %v", err)
	}
}

func TestRunDryRunKeepsStaleDirectories(t *testing.T) {
	root := t.TempDir()
	stale := filepath.Join(root, "stale")
	if err := os.Mkdir(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)
	if err := os.Chtimes(stale, now.Add(-72*time.Hour), now.Add(-72*time.Hour)); err != nil {
		t.Fatal(err)
	}
	janitor := NewJanitor(root, 24*time.Hour, true)
	janitor.Now = func() time.Time { return now }
	report := janitor.Run()
	if report.Removed != 0 || len(report.Candidates) != 1 {
		t.Fatalf("unexpected dry-run report: %+v", report)
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatalf("dry-run removed directory: %v", err)
	}
}

func TestWriteJSONShape(t *testing.T) {
	report := Report{
		Root:    "/tmp",
		TTL:     "24h0m0s",
		DryRun:  true,
		Scanned: 2,
		Candidates: []Candidate{{
			Name:       "cache",
			Path:       "/tmp/cache",
			AgeSeconds: 90000,
			Modified:   "2024-01-01T00:00:00Z",
		}},
	}
	var buf bytes.Buffer
	if err := writeJSON(&buf, report); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "\"dry_run\": true") {
		t.Fatalf("missing dry_run field: %s", out)
	}
	if !strings.Contains(out, "\"candidates\": [") {
		t.Fatalf("missing candidates array: %s", out)
	}
	if !strings.Contains(out, "\"age_seconds\": 90000") {
		t.Fatalf("missing age_seconds: %s", out)
	}
}
