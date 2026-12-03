---
title: Generating your own tiny placeholder
weight: 4
---

When generating responsive images, Media Library creates a tiny JPEG and wraps it in a blurred SVG data URI. To use another placeholder, replace `Config.Placeholder`:

```go
func configurePlaceholder(cfg *medialibrary.Config) {
    cfg.Placeholder = func(ctx context.Context, tinyJPEG []byte, size medialibrary.ImageInfo) (string, error) {
        return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(tinyJPEG), ctx.Err()
    }
}
```

The callback receives a tiny JPEG and its dimensions. Return the placeholder's data URI or URL. `EmbeddedPlaceholder` is the default implementation.

Set the callback to nil to disable placeholders.
