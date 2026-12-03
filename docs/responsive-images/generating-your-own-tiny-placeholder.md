---
title: Generating your own tiny placeholder
weight: 4
---

When generating responsive images, Media Library creates a tiny JPEG and wraps it in a blurred SVG data URI. To use another placeholder, replace `Config.Placeholder`:

```go
cfg.Placeholder = func(ctx context.Context, tinyJPEG []byte, size medialibrary.ImageInfo) (string, error) {
    return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(tinyJPEG), ctx.Err()
}
```

The callback receives an at-most-32-pixel-wide JPEG and its dimensions. Return a data URI or an application-safe URL. Return an error to fail generation. `EmbeddedPlaceholder` is the default implementation and is exported for reuse.

Set the callback to nil to disable placeholders. This also removes a previously saved placeholder when responsive images are regenerated.
