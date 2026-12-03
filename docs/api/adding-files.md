---
title: Adding files
weight: 1
---

All add methods return a single-use `*FileAdder`. They do not perform I/O until `ToMediaCollection`.

The model-first functions take context and a saved model pointer, for example `medialibrary.AddMedia(ctx, &article, localPath)` or `medialibrary.AddMediaFromString(ctx, &article, text)`. Every starting method below has this form as a package function. Primary keys and morph aliases use Laravel's model metadata, not route keys.

The following lower-level methods on `*Library` accept an explicit `Owner`. Use `OwnerOf(&article)` to derive it when selecting a named connection or a custom store.

## Starting methods

- `AddMedia(owner, localPath)` reads a local file and removes the source after commit.
- `AddMediaFromDisk(owner, key, disk)` reads a configured storage disk and removes the source after commit.
- `AddMediaFromURL(owner, url)` streams a trusted HTTP(S) URL through the configured downloader.
- `AddMediaFromStream(owner, filename, reader)` reads an `io.Reader`. The caller retains ownership of that reader.
- `AddMediaFromUpload(owner, header)` opens a `*multipart.FileHeader` from your validated request.
- `AddMediaFromString(owner, text)` stores a string as `text.txt` unless renamed.
- `AddMediaFromBase64(owner, filename, encoded)` accepts standard base64 or a base64 data URI. Invalid data returns a decoding error.

The owner must have nonempty type and ID values. The final read is limited to `MaxFileSize + 1`, then oversized inputs return `ErrTooLarge`. Inputs are buffered up to that limit. Original media is not an unbounded-memory streaming upload API.

## Middle methods

- `PreservingOriginal()` keeps local and disk sources.
- `UsingName(name)` sets display metadata.
- `UsingFileName(filename)` selects the filename before sanitization.
- `WithCustomProperties(map[string]any)` stores JSON metadata.
- `WithManipulations(map[string][]Manipulation)` stores wildcard or conversion-specific operations.
- `StoringConversionsOnDisk(disk)` overrides the derivative disk for this upload.
- `WithResponsiveImages()` requests responsive variants of the original.
- `SetOrder(order)` selects the initial display order.
- `SanitizingFileName(func(string) (string, error))` replaces the filename sanitizer and its extension policy.

## Finishing methods

```go
media, err := adder.ToMediaCollection(ctx, "images", "public")
```

The disk argument is optional. Empty collection selects `default`. Storage happens before conversion dispatch. A conversion failure can therefore return a saved media item and an error. Inspect the returned ID before retrying an entire attachment, or you may create a duplicate.

`SanitizeFileName` is exported for custom sanitizers that retain the default extension checks. `errors.Is` works with `ErrFileName`, `ErrTooLarge`, `ErrRejected` and `ErrConflict`.
