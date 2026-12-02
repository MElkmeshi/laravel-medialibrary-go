---
title: Storing media-specific manipulations
weight: 3
---

Sometimes you only want to tweak a single image rather than every image on a model. Attach media-specific manipulations when adding it:

```go
media, err := library.AddMedia(owner, pathToFile).
    WithManipulations(map[string][]medialibrary.Manipulation{
        "thumb": {{Operation: "orientation", Arguments: []float64{90}}},
    }).ToMediaCollection(ctx, "images")
```

The keys are conversion names. Media-specific manipulations run before the conversion's own manipulation list and dimensions. Operations are ordered, not a Go map of method names. The [conversion API](../api/defining-conversions.md) lists accepted operations and arguments.

## Targeting multiple conversions

Add an entry for each conversion you want to change. Use `"*"` to apply operations to every conversion. Wildcard operations run first, then the conversion-specific list, then the profile's conversion settings.

```go
media.Manipulations = map[string][]medialibrary.Manipulation{
    "*": {{Operation: "orientation", Arguments: []float64{90}}},
    "thumb": {{Operation: "greyscale"}},
}
err = library.Save(ctx, &media)
```

Saving changed manipulations requests regeneration using the current profile. Workers re-read the persisted specification. No live Image object, driver or callback is serialized. Do not accept unrestricted image operations directly from a public request. Validate which operations and values your application allows.
