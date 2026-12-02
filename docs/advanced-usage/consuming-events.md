---
title: Consuming events
weight: 8
---

Media Library dispatches native Laravel events:

- `MediaAdded` contains the saved media, after the original is stored.
- `ConversionStarting` contains the media and conversion name, before conversion begins.
- `ConversionCompleted` contains the media and conversion name, after its file and metadata are saved.
- `ResponsiveImagesGenerated` contains the media and source conversion name.
- `CollectionCleared` contains the owner and collection name.
- `MediaDeleted` contains the deleted snapshot, after file cleanup succeeds.

Register typed listeners in your application:

```go
app.Listeners(laravel.Listen(func(ctx context.Context, e medialibrary.MediaAdded) error {
    slog.InfoContext(ctx, "Media stored", "id", e.Media.ID)
    return nil
}))
```

Here `app` is your `*laravel.Registrar`. Laravel Go does not discover listener classes. Events dispatched inside a database transaction wait for its commit. After-commit listener failures go to Laravel's error reporter rather than undoing committed data.

The Go events carry portable snapshots and conversion names rather than temporary local paths or PHP class instances. Re-read current media when your listener needs changes made by another worker.
