---
title: Creating a custom image generator
weight: 2
---

To create thumbnails for another file type, implement `Generator`:

```go
type Generator interface {
    Supports(medialibrary.Media) bool
    Generate(context.Context, []byte, medialibrary.Media, medialibrary.Conversion) ([]byte, error)
}
```

`Generate` receives the bounded original bytes, media metadata and selected conversion. Return image bytes that Image can decode. Return an error on failure, never an empty successful result. Respect context cancellation and remove any temporary files you create.

Register the implementation at the start of the default processor's `Generators` list. You can also replace `Config.Processor` entirely by implementing `ImageProcessor`. That interface adds `Supports(Media) bool` and `Convert(context.Context, []byte, Media, Conversion) ([]byte, ImageInfo, error)`.

The library invokes the chosen processor in synchronous requests, registered queue jobs, responsive-image generation and regeneration commands. Custom conversion jobs should call `Library.PerformConversions` so these rules still apply.
