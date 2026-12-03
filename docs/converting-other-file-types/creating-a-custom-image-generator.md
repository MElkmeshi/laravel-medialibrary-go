---
title: Creating a custom image generator
weight: 2
---

If you want thumbnails for a file type that isn't supported out of the box, you can write your own image generator.

## Writing the generator

Implement `Generator`:

```go
type Generator interface {
    Supports(medialibrary.Media) bool
    Generate(context.Context, []byte, medialibrary.Media, medialibrary.Conversion) ([]byte, error)
}
```

`Supports` tells Media Library whether your generator can handle a file. `Generate` receives the original bytes, media item and conversion. Return image bytes that Image can decode, or an error if generation fails.

## Registering your generator

Add your implementation at the start of the default processor's `Generators` list. Your generator is used when conversions run, including queued jobs and regeneration.

## Passing configuration to a custom generator

Set fields on your generator before adding it to the list. Unlike PHP's container-resolved classes, Go receives the configured generator value directly.
