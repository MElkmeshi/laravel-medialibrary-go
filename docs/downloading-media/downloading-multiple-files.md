---
title: Downloading multiple files
weight: 2
---

Use `WriteZIP` to stream several originals to an `io.Writer` without buffering every file in memory:

```go
func downloadZIP(ctx context.Context, writer io.Writer, items []medialibrary.Media) error {
    return medialibrary.From(ctx).WriteZIP(ctx, writer, items)
}
```

Authorize every selected item before writing. The caller owns the writer and any HTTP content headers. If an error occurs after output starts, the archive may be incomplete and the response status may already be committed.

Duplicate filenames receive numbered suffixes. Set the custom property `zip_filename_prefix` to group files into subfolders.

Unlike PHP's download builder, the Go API takes the selected `[]Media` and a writer directly. It uses Laravel's configured disk streams for each item.

## Customizing ZIP options

Go's `WriteZIP` does not expose PHP ZipStream options. Use Go's `archive/zip` with `ReadStream` if you need custom archive settings.
