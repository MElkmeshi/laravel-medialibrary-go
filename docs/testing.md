---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` and `staticcheck ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Install Staticcheck with `go install honnef.co/go/tools/cmd/staticcheck@latest` if needed. Format code with `gofmt -w .`.

Native processing tests need ImageMagick 7, FFmpeg and Ghostscript. The suite exercises Laravel's model relationships, inverse morph loading, custom model stores and hooks, forward migration of legacy metadata, queued jobs, tenant connections, events, disk storage and application view overrides. Attribute injection attempts must fail or remain escaped.
