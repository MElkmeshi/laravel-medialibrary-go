---
title: Using a custom directory structure
weight: 5
---

By default, files are stored under `{media-id}/`. Conversions use its `conversions/` subdirectory and responsive variants use `responsive-images/`. Named database connections add `connections/{connection}/` before the ID to prevent equal IDs on different databases from sharing a file.

Set `Config.Prefix` to add a dedicated root prefix. To replace the structure, implement `PathGenerator`:

```go
type UUIDPaths struct{}

func (UUIDPaths) Directory(media medialibrary.Media, kind string) string {
    return path.Join(media.UUID, kind)
}
```

Register it with `cfg.Paths = UUIDPaths{}`. `kind` is empty for originals, `conversions` for conversions, or `responsive-images` for responsive variants. The full media snapshot lets a generator vary paths by owner type or other saved metadata.

Return a disk-relative directory without `..`, absolute separators or backslashes. Paths must uniquely identify each media item. Shared directories are allowed, but shared file paths are not. Storage drivers cannot generally make a cross-database name reservation atomic.

Changing the generator does not relocate tracked files. Avoid deriving paths from metadata that will change, or use an explicit copy/move action. Deletion uses saved paths rather than guessing the old directory structure.
