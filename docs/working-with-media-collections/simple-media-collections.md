---
title: Simple media collections
weight: 1
---

Media collections group files by name. A collection does not need to be registered before use:

```go
photo, err := library.AddMedia(owner, "photo.jpg").ToMediaCollection(ctx, "images")
document, err := library.AddMedia(owner, "manual.pdf").ToMediaCollection(ctx, "downloads")
images, err := library.GetMedia(ctx, owner, "images")
```

Use `""` or `"default"` for the default collection. Use `"*"` when retrieving or clearing all collections. Collection names are scoped to an owner.

To validate files, choose disks, define fallbacks or limit the number of files, [define the collection](defining-media-collections.md) in a profile.
