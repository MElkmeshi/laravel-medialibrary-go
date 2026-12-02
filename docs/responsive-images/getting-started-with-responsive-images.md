---
title: Getting started with responsive images
weight: 1
---

Responsive images let the browser choose a file suited to the image's rendered width and device pixel ratio.

Generate variants when attaching an original:

```go
media, err := library.AddMedia(owner, pathToImage).
    WithResponsiveImages().ToMediaCollection(ctx, "images")
```

Set `Collection.Responsive = true` to do this for every upload in a collection. Set `Conversion.Responsive = true` to generate variants of a converted image instead.

## Rendering responsive images

```go
markup, err := library.ImageHTML(ctx, media, "", map[string]string{
    "alt": "A mountain reflected in a lake",
    "sizes": "(max-width: 600px) 100vw, 600px",
    "loading": "lazy",
})
```

Reload the media after its worker completes. `ImageHTML` adds a `srcset` when responsive variants exist. Set `sizes` to match your layout, otherwise it defaults to `100vw`. Use `Srcset` if you render your own template.

## Progressive image loading

Generation stores a tiny JPEG inside a blurred SVG data URI in `Media.Placeholders`. The URI is included as a `1w` candidate in the generated `srcset`. The Go renderer does not inject inline JavaScript or guess the element's layout width.

For PHP-style progressive sizing, render your own component using the placeholder, start with a small `sizes` value, then set the measured width when the real image should load. Your application owns that client behavior and its content-security policy.
