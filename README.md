# tjanitor-go

Scans one level under a root for child directories whose modification time is older than the TTL. Symlinks and regular files are skipped. The root itself is never a candidate.

Use --dry-run to preview removals and --json to emit the same report for scripts.

    go run . /tmp --ttl 24h --dry-run --json

Run tests:

    go test ./...
