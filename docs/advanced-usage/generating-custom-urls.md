---
title: Generating custom URLs
weight: 9
---

By default, Media Library delegates URLs to the selected Laravel storage disk. Replace `Config.URL` for a CDN, proxy or application route:

```go
cfg.URL = func(ctx context.Context, media medialibrary.Media, conversion string) (string, error) {
    return "/media/" + media.UUID + "?conversion=" + url.QueryEscape(conversion), nil
}
```

This callback owns the complete URL policy, including versioning. The ordinary `VersionURLs` behavior does not modify a custom callback's result. Return application-safe URLs when using `ImageHTML`.

The callback is also used by `FirstURL` when media exists. Empty-collection fallbacks come from the collection profile. `TemporaryURL` remains a disk operation because private URL signatures depend on that driver.
