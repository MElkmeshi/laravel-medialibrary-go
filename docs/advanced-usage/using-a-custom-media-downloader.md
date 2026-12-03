---
title: Using a custom media downloader
weight: 6
---

When you call `AddMediaFromURL`, Media Library uses Laravel's configured HTTP client to download the file. If the file requires custom headers or other HTTP settings, replace `Config.Downloader`:

```go
func configureDownloader(cfg *medialibrary.Config, client *http.Client) {
    cfg.Downloader = func(ctx context.Context, url string) (io.ReadCloser, error) {
        request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
        if err != nil {
            return nil, err
        }
        request.Header.Set("X-Application", "media-library")
        response, err := client.Do(request)
        if err != nil {
            return nil, err
        }
        if response.StatusCode < 200 || response.StatusCode >= 300 {
            response.Body.Close()
            return nil, fmt.Errorf("download returned %s", response.Status)
        }
        return response.Body, nil
    }
}
```

The callback returns a response body that Media Library closes after reading.

Only pass trusted URLs unless your downloader enforces a strict host allowlist, including redirect targets and private addresses. Checking the HTTP scheme alone does not prevent SSRF.

## Using Laravel's HTTP client downloader

The default `medialibrary.DownloadURL` already uses Laravel's HTTP client. You can fake requests with the framework's HTTP testing tools without replacing the downloader.
