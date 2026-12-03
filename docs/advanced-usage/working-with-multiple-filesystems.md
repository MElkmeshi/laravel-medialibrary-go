---
title: Working with multiple filesystems
weight: 1
---

By default, Media Library stores files on the disk selected by `Config.Disk`. You can store files on any filesystem disk configured in your Laravel app. Pass the disk name after the collection name in `ToMediaCollection`.

## Storing conversions on a separate disk

Use `StoringConversionsOnDisk` to store conversions and responsive images on another disk:

```go
func addDownload(ctx context.Context, article *Article, pathToFile string) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, pathToFile).
        StoringConversionsOnDisk("public").
        ToMediaCollection(ctx, "downloads", "private")
}
```

The original goes to `private`. Conversions and responsive images go to `public`.

### Configuring a default conversions disk

Set `Config.ConversionsDisk` to choose a default disk for all conversions. Disk selection follows this order, highest first:

1. `StoringConversionsOnDisk` on the file adder
2. `ConversionsDisk` on the collection
3. `Config.ConversionsDisk`
4. The original file's disk
