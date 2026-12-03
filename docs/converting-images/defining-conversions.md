---
title: Defining conversions
weight: 1
---

When you add files to Media Library, it can automatically create derived versions such as thumbnails and banners. By default, converted images are saved as JPEG.

Under the hood, the default processor uses [spatie/image-go](https://github.com/spatie/image-go) for manipulations. See [image generators](../converting-other-file-types/using-image-generators.md) for PDF, SVG and video requirements.

## A single conversion

Define conversions in the owner's profile:

```go
func configureConversions(cfg *medialibrary.Config) {
    cfg.Profiles["article"] = medialibrary.StaticProfile{
        MediaConversions: []medialibrary.Conversion{{
            Name: "thumb", Width: 368, Height: 232,
            Manipulations: []medialibrary.Manipulation{
                {Operation: "sharpen", Arguments: []float64{10}},
            },
        }},
    }
}
```

Now add an image. Alongside the original file, Media Library generates the `thumb` conversion. Retrieve it with `library.URL(ctx, media, "thumb")` after the worker finishes.

Use `Format: "webp"` to select a format, or `KeepOriginalFormat: true` to retain the source image's extension. The installed ImageMagick build must support that encoder.

## Using multiple conversions

You can register as many conversions as you need. Add each one to `MediaConversions` with its own name. Set `Manipulations` to apply effects such as sepia, borders or cropping. See the [API reference](../api/defining-conversions.md) for the available operations.

## Performing conversions on specific collections

By default, a conversion runs on files in every collection. Set `Collections: []string{"images", "downloads"}` to restrict it to those collections.

## Using a specific disk

Set a collection's `ConversionsDisk` to store its conversions on a different disk than its originals.

## Queuing conversions

Conversions are queued by default. Set `Config.QueueConversions = false` to run them synchronously. To override one conversion, set `Queued: new(false)` or `Queued: new(true)`. Go 1.27 permits pointers to these literal values.

Configure Laravel's queue connection and run `laravel queue:work` to process queued conversions.

## Deferred conversions

Go does not have PHP's deferred-after-response conversion mode. Use queued or synchronous conversions instead.

## Using media properties in a conversion

Implement `Profile.Conversions(media Media)` or `Collection.Conversions` when a conversion depends on the media's properties, such as its owner or custom properties.
