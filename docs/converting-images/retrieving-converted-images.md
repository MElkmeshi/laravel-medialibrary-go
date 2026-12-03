---
title: Retrieving converted images
weight: 2
---

Use the conversion's name to retrieve its URL, disk path or stream:

```go
func thumbnailURL(ctx context.Context, media medialibrary.Media) (string, error) {
    return medialibrary.From(ctx).URL(ctx, media, "thumb")
}
```

Use `Path(media, "thumb")` for the disk and key, or `ReadStream(ctx, media, "thumb")` to read the file. Close the stream when finished.

## Checking whether a queued conversion is ready

Conversions are queued by default. Until the worker generates a conversion, these methods return `ErrConversion`, rather than PHP's URL to a not-yet-generated file.

Check `media.HasGeneratedConversion("thumb")`, or choose an available derivative and fall back to the original:

```go
func availableURL(ctx context.Context, media medialibrary.Media) (string, error) {
    name := media.AvailableConversion("small", "thumb")
    return medialibrary.From(ctx).URL(ctx, media, name)
}
```

The first available conversion in your list is used, falling back to the original. Reload the media with `Find` after a worker finishes to see its generated conversions.
