package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Candidate struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	AgeSeconds int64  `json:"age_seconds"`
	Modified   string `json:"modified"`
}

type Report struct {
	Root       string      `json:"root"`
	TTL        string      `json:"ttl"`
	DryRun     bool        `json:"dry_run"`
	Scanned    int         `json:"scanned"`
	Removed    int         `json:"removed"`
	Skipped    int         `json:"skipped"`
	Candidates []Candidate `json:"candidates"`
	Errors     []string    `json:"errors,omitempty"`
}

type Janitor struct {
	Root   string
	TTL    time.Duration
	DryRun bool
	Now    func() time.Time
}

func NewJanitor(root string, ttl time.Duration, dryRun bool) *Janitor {
	return &Janitor{Root: root, TTL: ttl, DryRun: dryRun, Now: time.Now}
}

func (j *Janitor) Run() Report {
	report := Report{
		Root:       j.Root,
		TTL:        j.TTL.String(),
		DryRun:     j.DryRun,
		Candidates: []Candidate{},
	}
	entries, err := os.ReadDir(j.Root)
	if err != nil {
		report.Errors = append(report.Errors, err.Error())
		return report
	}
	now := j.Now()
	for _, entry := range entries {
		report.Scanned++
		path := filepath.Join(j.Root, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			report.Errors = append(report.Errors, err.Error())
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			report.Skipped++
			continue
		}
		age := now.Sub(info.ModTime())
		if age < j.TTL {
			report.Skipped++
			continue
		}
		report.Candidates = append(report.Candidates, Candidate{
			Name:       entry.Name(),
			Path:       path,
			AgeSeconds: int64(age.Seconds()),
			Modified:   info.ModTime().UTC().Format(time.RFC3339),
		})
		if j.DryRun {
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			report.Errors = append(report.Errors, err.Error())
			continue
		}
		report.Removed++
	}
	sort.Slice(report.Candidates, func(i, k int) bool {
		return report.Candidates[i].Path < report.Candidates[k].Path
	})
	return report
}

func writeJSON(w io.Writer, report Report) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
