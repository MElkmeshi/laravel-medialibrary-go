---
title: Adding files
weight: 1
---

Adding a file to Media Library follows a simple three-step chain. Pick a starting method, chain any middle methods you need, and end with a finishing method:

```go
func addFile(ctx context.Context, article *Article, pathToFile string) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, pathToFile).
        UsingName("My file").
        ToMediaCollection(ctx, "downloads")
}
```

## Starting methods

These package functions take a context and saved model pointer, followed by the source:

### `AddMedia`

`AddMedia(ctx, article, localPath)` adds a local file. By default, the source is removed after the transaction commits.

### `AddMediaFromURL`

`AddMediaFromURL(ctx, article, url)` downloads an HTTP(S) URL. Only pass trusted URLs, or use a downloader with a strict host allowlist to prevent SSRF.

### `AddMediaFromDisk`

`AddMediaFromDisk(ctx, article, key, disk)` adds a file from a configured storage disk. Unless you call `PreservingOriginal`, the source is removed afterward.

### `AddMediaFromUpload`

`AddMediaFromUpload(ctx, article, header)` adds a `*multipart.FileHeader` from your request. Iterate over uploaded files to add several attachments.

### `AddMediaFromBase64`

`AddMediaFromBase64(ctx, article, filename, encoded)` decodes standard base64 or a base64 data URI.

### `AddMediaFromString`

`AddMediaFromString(ctx, article, text)` creates a file named `text.txt`. Use `UsingFileName` to change it.

### `AddMediaFromStream`

`AddMediaFromStream(ctx, article, filename, reader)` adds an `io.Reader`. The caller is responsible for closing it.

The same starting methods are available on `*Library` with an explicit `Owner` instead of context and model. Use `OwnerOf` to derive the identity when selecting a named database connection.

## Middle methods

### `PreservingOriginal`

Keeps the original file in place instead of deleting it after storing.

### `UsingName`

Sets the display name, which defaults to the filename without its extension.

### `UsingFileName`

Sets the filename stored on disk.

### `SanitizingFileName`

Replaces the filename sanitizer with a `func(string) (string, error)`. This also replaces the default extension checks.

### `WithCustomProperties`

Attaches metadata using a `map[string]any`.

### `WithManipulations`

Sets media-specific manipulations applied before each conversion's own manipulations. Pass a `map[string][]medialibrary.Manipulation` keyed by conversion name.

### `WithResponsiveImages`

Generates responsive image variations for this media item.

### `StoringConversionsOnDisk`

Stores conversions and responsive images for this upload on a different disk than the original.

### `SetOrder`

Sets the item's initial display order.

## Finishing methods

### `ToMediaCollection`

`ToMediaCollection(ctx, "images", "public")` saves the media record, stores the file and triggers conversions. The disk argument is optional. An empty collection name selects `default`.

A conversion failure can return a saved media item together with an error. Check the returned ID before retrying the whole attachment to avoid duplicates.
