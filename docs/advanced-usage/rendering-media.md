---
title: Rendering media
weight: 5
---

Call `ImageHTML` to render an escaped `<img>` element:

```go
markup, err := library.ImageHTML(ctx, media, "thumb", map[string]string{
    "alt": "A city at dusk", "class": "article-image",
})
```

Responsive metadata adds a `srcset` automatically. Read [customizing the rendered HTML](../responsive-images/customizing-the-rendered-html.md) for allowed attributes and application templates.

The function returns a string and an error. Do not ignore an error or mark arbitrary user content as trusted HTML. For a missing queued conversion, use `media.AvailableConversion("thumb")` before rendering to fall back to the original.
