---
title: Consuming events
weight: 8
---

Media Library dispatches six events you can listen for in your application.

### `MediaAdded`

Dispatched after a media file has been stored. `Media` contains the saved media item.

### `ConversionStarting`

Dispatched right before a conversion starts. Contains the media and conversion name.

### `ConversionCompleted`

Dispatched after a conversion finishes. Contains the media and conversion name.

### `ResponsiveImagesGenerated`

Dispatched after responsive images have been generated. Contains the media and source conversion name.

### `CollectionCleared`

Dispatched after a collection is cleared. Contains the owner and collection name.

### `MediaDeleted`

Dispatched after a media item and its files have been deleted. Contains the deleted media item.

## Listening for events

Register typed listeners in your package's `Register` method:

```go
type MediaEvents struct{}

func (MediaEvents) Register(app *laravel.Registrar) error {
    app.Listeners(laravel.Listen(func(ctx context.Context, e medialibrary.MediaAdded) error {
        slog.InfoContext(ctx, "Media stored", "id", e.Media.ID)
        return nil
    }))
    return nil
}
```

Add `MediaEvents{}` to your application's packages. Go listeners are registered explicitly rather than discovered automatically. Events dispatched inside a database transaction wait for its commit.
