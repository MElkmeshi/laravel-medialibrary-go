---
title: Using a custom file removal strategy
weight: 5
---

The default strategy removes the original and every tracked conversion and responsive image. It deletes exact files, not directories, so another media item's files in a shared directory survive.

Replace `Config.RemoveFiles` to use another policy:

```go
cfg.RemoveFiles = func(ctx context.Context, media medialibrary.Media) error {
    return storage.Use(media.Disk).Delete(ctx, media.OriginalPath)
}
```

This example intentionally leaves derivatives behind. A real replacement must remove or archive all files it owns and return failures. The callback runs after the outermost database transaction commits. A rollback never deletes the original.

After-commit cleanup cannot roll back an already committed database deletion. Laravel reports those callback failures to its error reporter. Monitor that reporter and use a dedicated-prefix orphan scan to recover leftovers when appropriate. Configure your own durable cleanup action if your storage requires retries independent of the request.
