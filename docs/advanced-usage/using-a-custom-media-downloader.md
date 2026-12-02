---
title: Using a custom media downloader
weight: 6
---

The default downloader streams HTTP responses through Laravel's configured HTTP client. Non-2xx responses return an error. Upload size limits apply while reading the response.

Replace `Config.Downloader` to customize authentication, proxying, redirects or host restrictions:

```go
cfg.Downloader = func(ctx context.Context, url string) (io.ReadCloser, error) {
    return medialibrary.DownloadURL(ctx, url)
}
```

The callback must respect cancellation and return a body the library can close. This example delegates unchanged to the default implementation. A production replacement can use Laravel's HTTP client or a configured `net/http.Client`.

Only pass trusted URLs unless your replacement enforces an allowlist, including redirect targets and resolved private addresses. An HTTP scheme check alone does not prevent SSRF. Do not disable TLS verification to work around certificate errors.
