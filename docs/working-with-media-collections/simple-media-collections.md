---
title: Simple media collections
weight: 1
---

You can group your media in collections. A collection does not need to be registered before use:

```go
func addPhoto(ctx context.Context, article *Article) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, "photo.jpg").
        ToMediaCollection(ctx, "images")
}
```

Use another collection name, such as `"downloads"`, to keep documents separate from images. Retrieve a collection with `GetMedia(ctx, owner, "images")`.

Use `""` or `"default"` for the default collection. Pass `"*"` to retrieve all collections.

To validate files, choose disks, define fallbacks or limit the number of files, [define the collection](defining-media-collections.md) in a profile.
