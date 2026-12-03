---
title: Generating custom URLs
weight: 9
---

Whenever you call `URL`, Media Library delegates URL generation to the selected Laravel storage disk. To use a custom controller or CDN domain, replace `Config.URL`:

```go
func configureURLs(cfg *medialibrary.Config) {
    cfg.URL = func(ctx context.Context, media medialibrary.Media, conversion string) (string, error) {
        return "/media/" + media.UUID + "?conversion=" + url.QueryEscape(conversion), nil
    }
}
```

The callback returns the complete URL, including any version query string you want. `TemporaryURL` still uses the disk's temporary-URL support.
