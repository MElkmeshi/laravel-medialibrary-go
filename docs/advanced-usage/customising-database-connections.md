---
title: Customising database connections
weight: 13
---

## Media model connection

By default, media uses the database connection carried by the caller's context. Select a named Laravel connection explicitly when media and its queued work belong elsewhere:

```go
func attachTenantFile(ctx context.Context, article *Article, pathToFile string) (medialibrary.Media, error) {
    library := medialibrary.From(ctx).OnConnection("tenant")
    owner, err := medialibrary.OwnerOf(article)
    if err != nil {
        return medialibrary.Media{}, err
    }
    return library.AddMedia(owner, pathToFile).ToMediaCollection(ctx, "images")
}
```

`OnConnection` returns a library handle for that connection. Queued conversions use the same connection.

For an application-wide choice, set `Config.Connection`. Configure the named connection and run the media migrations on it before use. This setting does not change the connection used by the migration runner.

## Parent model connection

Unlike PHP, the model-first functions do not automatically select the parent model's database connection. Choose `OnConnection` explicitly in your tenant-aware action, as shown above.
