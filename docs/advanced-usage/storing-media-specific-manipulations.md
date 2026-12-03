---
title: Storing media-specific manipulations
weight: 3
---

Sometimes you only want to tweak a single image rather than every image on a model. Attach media-specific manipulations when adding it:

```go
func addRotatedPhoto(ctx context.Context, article *Article, pathToFile string) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, pathToFile).
        WithManipulations(map[string][]medialibrary.Manipulation{
            "thumb": {{Operation: "orientation", Arguments: []float64{90}}},
        }).ToMediaCollection(ctx, "images")
}
```

The keys are conversion names. Media Library runs these manipulations first, then applies the conversion's own manipulations. The [conversion API](../api/defining-conversions.md) lists accepted operations and arguments.

You can also update manipulations on an existing media item. Saving it triggers conversion regeneration:

```go
func rotateThumbnail(ctx context.Context, media medialibrary.Media) error {
    media.Manipulations = map[string][]medialibrary.Manipulation{
        "thumb": {{Operation: "orientation", Arguments: []float64{90}}},
    }
    return medialibrary.From(ctx).Save(ctx, &media)
}
```

## Targeting multiple conversions

Add an entry for each conversion you want to change.

## Applying manipulations to all conversions with `*`

Use `"*"` to apply operations to every conversion. Wildcard manipulations run before conversion-specific ones:

```go
func rotateAll(ctx context.Context, media medialibrary.Media) error {
    media.Manipulations = map[string][]medialibrary.Manipulation{
        "*": {{Operation: "orientation", Arguments: []float64{90}}},
        "thumb": {{Operation: "greyscale"}},
    }
    return medialibrary.From(ctx).Save(ctx, &media)
}
```
