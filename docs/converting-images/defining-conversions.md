---
title: Defining conversions
weight: 1
---

When you add files to Media Library, it can automatically create derived versions such as thumbnails and banners. By default, converted images are saved as JPEG.

Under the hood, the default processor uses [spatie/image-go](https://github.com/spatie/image-go) for manipulations. See [image generators](../converting-other-file-types/using-image-generators.md) for PDF, SVG and video requirements.

## A single conversion

Define conversions in the owner's profile:

```go
cfg.Profiles["article"] = medialibrary.StaticProfile{
    MediaConversions: []medialibrary.Conversion{{
        Name: "thumb", Width: 368, Height: 232, Fit: "crop",
        Manipulations: []medialibrary.Manipulation{
            {Operation: "sharpen", Arguments: []float64{10}},
        },
    }},
}
```

Now add an image. Alongside the original file, Media Library generates the `thumb` conversion. Retrieve it with `library.URL(ctx, media, "thumb")` after the worker finishes.

Use `Format: "webp"` to select a format, or `KeepOriginalFormat: true` to retain the source image's extension. The installed ImageMagick build must support that encoder.

## Using multiple conversions

Return as many conversions as needed. Each name must be unique, including names added by collection-level callbacks. Set `Manipulations` to an ordered list of operations. The [API reference](../api/defining-conversions.md) lists persistable operations. For the rest of Image's API, customize the default processor's image callback.

## Performing conversions on specific collections

An empty `Collections` list applies to every collection. Set `Collections: []string{"images", "downloads"}` to restrict it. Collection-level conversions apply only to that collection.

## Using media properties in a conversion

Implement `Profile.Conversions(media Media)` or `Collection.Conversions` to inspect custom properties, the owner ID, collection, name or MIME type. Workers read the current saved media and invoke this function again.

## Queuing conversions

Conversions are queued by default. Set `Config.QueueConversions = false` to run them synchronously. To override one conversion, set `Queued: new(false)` or `Queued: new(true)`. Go 1.27 permits pointers to these literal values.

The package does not start a worker for you. Configure a durable Laravel queue connection, migrate its tables when needed, and run `laravel queue:work`. A synchronous conversion returns its error to the caller. A queued conversion follows the job's retry policy.

PHP's deferred-after-response execution is not exposed. Choose an explicit queue or synchronous execution instead. Do not put request state or closures in a serialized job.
