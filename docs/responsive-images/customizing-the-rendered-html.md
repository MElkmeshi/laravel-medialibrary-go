---
title: Customizing the rendered HTML
weight: 3
---

Whenever you call `ImageHTML`, Media Library renders an `<img>` tag with the media URL and any responsive `srcset`. You can customize its Go template by publishing it:

```sh
laravel vendor:publish media-library
```

This publishes `image.html` to `resources/views/vendor/media-library`. Unlike PHP's four Blade views, Go uses one template for images with or without responsive variants. Edit it and include your application's views in `laravel.Options.Views`.

The view receives `medialibrary.ImageViewData` with `Media`, `URL`, `Srcset` and `Attributes`. For example:

```html
<figure>
    <img src="{{.URL}}"{{if .Srcset}} srcset="{{.Srcset}}"{{end}}{{range .Attributes}} {{.Name}}="{{.Value}}"{{end}}>
</figure>
```

Keep Go template escaping enabled for user-supplied values.
