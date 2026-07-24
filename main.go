package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

var errHelp = errors.New("help requested")

type Config struct {
	Root   string
	TTL    time.Duration
	DryRun bool
	JSON   bool
}

func parseArgs(args []string) (Config, error) {
	cfg := Config{TTL: 24 * time.Hour}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return cfg, errHelp
		case arg == "--dry-run":
			cfg.DryRun = true
		case arg == "--json":
			cfg.JSON = true
		case arg == "--ttl":
			i++
			if i >= len(args) {
				return cfg, errors.New("--ttl requires a duration")
			}
			if err := setTTL(&cfg, args[i]); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "--ttl="):
			if err := setTTL(&cfg, strings.TrimPrefix(arg, "--ttl=")); err != nil {
				return cfg, err
			}
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			if cfg.Root != "" {
				return cfg, errors.New("only one root directory is supported")
			}
			cfg.Root = arg
		}
	}
	if cfg.Root == "" {
		return cfg, errors.New("root directory is required")
	}
	return cfg, nil
}

func setTTL(cfg *Config, value string) error {
	ttl, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("invalid ttl %q: %w", value, err)
	}
	if ttl <= 0 {
		return errors.New("ttl must be positive")
	}
	cfg.TTL = ttl
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		usage(stdout)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "tjanitor: %v\n", err)
		usage(stderr)
		return 2
	}
	janitor := NewJanitor(cfg.Root, cfg.TTL, cfg.DryRun)
	report := janitor.Run()
	if cfg.JSON {
		if err := writeJSON(stdout, report); err != nil {
			fmt.Fprintf(stderr, "tjanitor: %v\n", err)
			return 1
		}
	} else {
		printReport(stdout, report)
	}
	if len(report.Errors) > 0 {
		return 1
	}
	return 0
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: tjanitor ROOT [--ttl 24h] [--dry-run] [--json]")
	fmt.Fprintln(w, "Removes child directories older than the ttl. The root itself is never removed.")
}

func printReport(w io.Writer, report Report) {
	mode := "remove"
	if report.DryRun {
		mode = "dry-run"
	}
	fmt.Fprintf(w, "%s root=%s ttl=%s scanned=%d stale=%d removed=%d skipped=%d\n",
		mode, report.Root, report.TTL, report.Scanned, len(report.Candidates), report.Removed, report.Skipped)
	for _, candidate := range report.Candidates {
		age := time.Duration(candidate.AgeSeconds) * time.Second
		fmt.Fprintf(w, "  %s age=%s\n", candidate.Path, age.Round(time.Minute))
	}
	for _, item := range report.Errors {
		fmt.Fprintf(w, "  error: %s\n", item)
	}
}
