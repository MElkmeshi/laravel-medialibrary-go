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

## Overriding the package view

`ImageHTML` renders Laravel Go's `media-library::image` view. Publish its Go template with:

```sh
laravel vendor:publish media-library
```

Edit `resources/views/vendor/media-library/image.html` and include your application's views in `laravel.Options.Views`, as with other Laravel Go templates. Application overrides take precedence over the embedded package view.

The view receives `medialibrary.ImageViewData` with `Media`, `URL`, `Srcset` and an ordered slice of `Attributes`. Each attribute has an allowlisted `Name` and an ordinary string `Value`. Keep contextual escaping enabled:

```html
<figure>
    <img src="{{.URL}}"{{if .Srcset}} srcset="{{.Srcset}}"{{end}}{{range .Attributes}} {{.Name}}="{{.Value}}"{{end}}>
</figure>
```

Custom templates are trusted application code. They must preserve escaping and must not mark user content as trusted HTML.
