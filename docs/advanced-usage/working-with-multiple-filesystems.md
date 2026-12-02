---
title: Working with multiple filesystems
weight: 1
---

Media Library uses Laravel's filesystem disks. Configure the disks in your host application, then select one while attaching a file:

```go
media, err := library.AddMedia(owner, pathToFile).
    StoringConversionsOnDisk("public").
    ToMediaCollection(ctx, "downloads", "private")
```

The original goes to `private`. Conversions and responsive images go to `public`.

The original disk precedence is explicit upload disk, collection disk, then `Config.Disk`. Conversion disk precedence is per-upload, collection, `Config.ConversionsDisk`, then the original disk.

Disk-relative paths are recorded on each media item. Changing the default disk does not move existing files. Use `Copy` or `Move` for that. Temporary URLs depend on the selected driver's support.

Custom Laravel filesystem drivers participate in reads, writes, URLs and deletion. No PHP filesystem adapter is needed.
