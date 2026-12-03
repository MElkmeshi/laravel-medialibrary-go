---
title: Outputting media
weight: 5
---

Stream a media file through a native Laravel response:

```go
return library.Download(r, media, "", false)
```

The final boolean selects inline display when true, otherwise the response is an attachment. Pass a conversion name to stream a derivative. Laravel handles range requests and disk streaming.

## Falling back when a conversion isn't ready

```go
conversion := media.AvailableConversion("thumb", "small")
return library.Download(r, media, conversion, true)
```

The first recorded conversion wins, or the original is used. Reload stale snapshots after a worker completes. The caller must authorize access before creating a response.

For a custom download filename or response headers, use Laravel's native response API with the disk and key returned by `Path` rather than changing stored metadata.
