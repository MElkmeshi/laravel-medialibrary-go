---
title: Outputting media
weight: 5
---

Stream a media file through a native Laravel response:

```go
func download(r *web.Request, media medialibrary.Media) *web.Response {
    return medialibrary.From(r).Download(r, media, "", false)
}
```

The final boolean selects inline display when true, otherwise the response is an attachment. Pass a conversion name to stream a derivative. Laravel handles range requests and disk streaming.

## Falling back when a conversion isn't ready

```go
func displayAvailable(r *web.Request, media medialibrary.Media) *web.Response {
    conversion := media.AvailableConversion("thumb", "small")
    return medialibrary.From(r).Download(r, media, conversion, true)
}
```

The first available conversion is used, falling back to the original. Authorize access before creating a response.

For a custom download filename or response headers, use Laravel's native response API with the disk and key returned by `Path` rather than changing stored metadata.
