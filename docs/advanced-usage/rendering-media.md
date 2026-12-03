---
title: Rendering media
weight: 5
---

When a media item represents an image, use `ImageHTML` to render an `<img>` tag pointing to its URL. Pass a conversion name to render a converted image:

```go
func thumbnailHTML(ctx context.Context, media medialibrary.Media) (string, error) {
    return medialibrary.From(ctx).ImageHTML(ctx, media, "thumb", map[string]string{
        "alt": "A city at dusk", "class": "article-image",
    })
}
```

## Adding HTML attributes

Pass attributes in the final map, as shown above. Values are escaped. Unlike PHP's renderer, styles and event-handler attributes are not accepted.

## Lazy loading

Add `"loading": "lazy"` to the attribute map to lazy load an image.

## Customizing the views

Responsive images add a `srcset` automatically. Read [customizing the rendered HTML](../responsive-images/customizing-the-rendered-html.md) to override the package's Go template.
