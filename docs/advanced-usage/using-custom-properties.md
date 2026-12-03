---
title: Using custom properties
weight: 2
---

You can attach arbitrary metadata to a media item using `WithCustomProperties`:

```go
func addLicensedFile(ctx context.Context, article *Article, pathToFile string) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, pathToFile).
        WithCustomProperties(map[string]any{"license": "CC0"}).
        ToMediaCollection(ctx, "images")
}
```

Use `CustomProperty` to read a property. Its boolean result tells you whether the property exists. Use `SetCustomProperty` and `ForgetCustomProperty` to change properties, then save the media item.

## Nested properties

Dot notation works for nested properties:

```go
func setAuthor(ctx context.Context, media medialibrary.Media) error {
    media.SetCustomProperty("author.name", "Ada")
    media.ForgetCustomProperty("license")
    return medialibrary.From(ctx).Save(ctx, &media)
}
```

Properties must be JSON-serializable.

## Filtering collections by custom properties

Go's `GetMedia` does not accept a property filter. Filter the returned slice using `CustomProperty`.

## Special custom properties

### ZIP file folders

By default, `WriteZIP` places files in the archive's root. Set `zip_filename_prefix` to group an item into a subfolder.
