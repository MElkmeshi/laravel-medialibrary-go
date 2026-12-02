---
title: Using custom properties
weight: 2
---

You can store custom properties alongside a media item:

```go
media, err := library.AddMedia(owner, pathToFile).
    WithCustomProperties(map[string]any{"license": "CC0"}).
    ToMediaCollection(ctx, "images")
```

Use dot notation for nested properties:

```go
media.SetCustomProperty("author.name", "Ada")
name, exists := media.CustomProperty("author.name")
media.ForgetCustomProperty("license")
err = library.Save(ctx, &media)
```

The boolean distinguishes a missing property from a stored null. Properties must be JSON-serializable. After a database round trip, JSON numbers use the decoder's standard numeric representation rather than preserving arbitrary Go numeric types.

Profiles receive saved custom properties when defining conversions. Changing an ordinary property does not automatically regenerate images. Call `Regenerate` when it changes the desired output.

`zip_filename_prefix` is reserved for the archive entry prefix used by `WriteZIP`.
