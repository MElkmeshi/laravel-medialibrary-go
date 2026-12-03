---
title: Customizing the rendered HTML
weight: 3
---

`ImageHTML` accepts `alt`, `class`, `id`, `sizes`, `loading`, `width`, `height`, `title`, `decoding`, `fetchpriority`, `data-*` and `aria-*` attributes. It escapes text and attribute values. Event handlers, arbitrary styles and custom URL attributes are rejected.

```go
markup, err := library.ImageHTML(ctx, media, "thumb", map[string]string{
    "class": "article-image",
    "alt": "Sunrise over the harbor",
    "width": "368",
    "height": "232",
})
```

For another element or a `<picture>` layout, call `URL` and `Srcset` and render your own Go template. Do not mark user-supplied HTML as trusted. A custom URL strategy must return safe application URLs.

The Go package does not publish Blade views. Template ownership stays with your application.
