---
title: Downloading multiple files
weight: 2
---

Use `WriteZIP` to stream several originals to an `io.Writer` without buffering every file in memory:

```go
err := library.WriteZIP(ctx, writer, items)
```

Authorize every selected item before writing. The caller owns the writer and any HTTP content headers. If an error occurs after output starts, the archive may be incomplete and the response status may already be committed.

Duplicate filenames receive numbered suffixes rather than overwriting another ZIP entry. Set the custom property `zip_filename_prefix` to a directory prefix. Absolute separators and `.` or `..` path segments are stripped, so entries stay inside the archive's intended hierarchy.

Unlike PHP's download builder, the Go API takes the selected `[]Media` and a writer directly. It uses Laravel's configured disk streams for each item.
