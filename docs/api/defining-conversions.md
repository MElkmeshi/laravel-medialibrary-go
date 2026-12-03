---
title: Defining conversions
weight: 2
---

Return `[]Conversion` from a profile or collection callback. See [defining conversions](../converting-images/defining-conversions.md) for examples.

## General fields

- `Name` is a unique path-safe conversion name.
- `Collections` restricts the collection names. Empty means every collection.
- `Queued` is a `*bool`. Nil inherits `Config.QueueConversions`.
- `Width` and `Height` select output bounds. Without `Fit`, a single dimension preserves the aspect ratio. With `Fit`, zero retains that original dimension, following Image Go.
- `Fit` selects Image's fit policy, such as `contain`, `max`, `crop`, `stretch`, `fill` or `fill-max`.
- `Format` selects an encoder. Empty means JPEG unless `KeepOriginalFormat` is true.
- `Quality` is an encoder quality from 0 to 100. Zero uses the default processor's quality.
- `NonOptimized` skips the external optimizer.
- `Responsive` generates responsive variants after this conversion.
- `PDFPage` selects a one-based page, defaulting to 1.
- `VideoSecond` selects a frame time.
- `Manipulations` contains ordered operations applied before the conversion's final dimensions.

## Persisted manipulations

`Manipulation` contains an `Operation`, numeric `Arguments`, an optional `Mode`, and an optional `Color`. It never accepts raw shell commands or ImageMagick argument lists.

Supported operations and argument order are:

- `width`, `height`, `quality`, `orientation`, `brightness`, `contrast`, `gamma`, `blur`, `sharpen` and `pixelate` take one value.
- `resize`, `fit` and `crop` take width and height. `fit` uses `Mode` for the fit policy, and `crop` uses it for Image's position.
- `manual-crop` and `focal-crop` take width, height, x and y.
- `focal-crop-and-resize` takes width, height and focal percentages x and y.
- `greyscale` and `sepia` take no arguments.
- `colorize` takes red, green and blue adjustments.
- `flip` takes no numeric arguments and uses `Mode` of `horizontal`, `vertical` or `both`.
- `border` takes width, uses `Mode` of `expand`, `overlay` or `shrink`, and uses `Color` for the border.

The default processor rejects unknown operations, wrong argument counts and non-finite values. Integer arguments must be whole numbers representable by Go's `int`. Image's own value ranges also apply. `crop` positions use Image Go's constants, such as `Center`, `West` and `NorthEast`.

## Customizing image processing

`NewDefaultProcessor()` creates the standard generators and default Image Optimizer chain. Replace its `Generators`, `Options`, `Optimizer` or `Configure` fields before registering the package:

```go
processor := medialibrary.NewDefaultProcessor()
processor.Options = []image.Option{image.WithDriver(image.MagickDriver{Binary: "/opt/image/bin/magick"})}
processor.Configure = func(ctx context.Context, pixels *image.Image, media medialibrary.Media, conversion medialibrary.Conversion) error {
    if conversion.Name == "thumb" {
        pixels.Greyscale()
    }
    return pixels.Err()
}
pkg := medialibrary.New(func(cfg *medialibrary.Config) {
    cfg.Processor = processor
})
```

Here `image` imports `github.com/spatie/image-go`. The callback runs after persisted manipulations, final dimensions and quality, and before encoding. It has access to Image's full API for trusted application-level operations such as text and watermarks. Callbacks stay in startup configuration and workers resolve them again. Never serialize a live `*image.Image`.

Setting `Optimizer` to nil disables optimization. A nil generator list uses `DefaultGenerators()`, while an empty non-nil list disables every generator. `DefaultProcessor{}` uses the default generators without an optimizer. Replace `Config.Processor` entirely to implement another image engine.

## Replacing jobs

`Config.ConversionJob` and `Config.ResponsiveJob` are `JobFactory` values. Each contains a registered `Prototype` and `Make func(JobPayload) any`. The factory must return exactly the registered type, including pointer versus value.

`JobPayload` carries `MediaID`, conversion `Names`, `OnlyMissing` and database `Connection`. A replacement's `Handle` should select `medialibrary.From(ctx).OnConnection(payload.Connection)` and call `PerformConversions` or `GenerateResponsive`. The framework serializes your actual replacement type and invokes it in the worker.

The default jobs retry three times with a five-second backoff. A deleted media row is treated as completed work. Your replacement can define native Laravel job options and middleware.
