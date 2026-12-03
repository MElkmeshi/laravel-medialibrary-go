---
title: Downloading a single file
weight: 1
---

Return a native Laravel download response from your handler:

```go
func downloadFile(r *web.Request, media medialibrary.Media) *web.Response {
    return medialibrary.From(r).Download(r, media, "", false)
}
```

The final boolean selects inline display when true. Pass a conversion name instead of `""` to download a derivative. Laravel handles streaming, range requests and the selected storage disk.

Authorize access before calling `Download`. The library does not install public media routes.

For non-HTTP consumers, use `ReadStream` and close the returned file. For supported private disks, `TemporaryURL` returns an expiring download URL.
