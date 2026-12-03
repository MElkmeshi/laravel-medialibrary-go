---
title: Using a custom directory structure
weight: 5
---

By default, files are stored under `{media-id}/`. Conversions use its `conversions/` subdirectory and responsive variants use `responsive-images/`. Named database connections add `connections/{connection}/` before the ID to prevent equal IDs on different databases from sharing a file.

## Writing a custom `PathGenerator`

Set `Config.Prefix` to add a root prefix. To change the directory layout, implement `PathGenerator`:

```go
type UUIDPaths struct{}

func (UUIDPaths) Directory(media medialibrary.Media, kind string) string {
    return path.Join(media.UUID, kind)
}
```

Register it with `cfg.Paths = UUIDPaths{}`. `kind` is empty for originals, `conversions` for conversions, or `responsive-images` for responsive variants. The full media snapshot lets a generator vary paths by owner type or other saved metadata.

Give every media item its own unique directory if you can. Return a disk-relative directory without `..`, absolute separators or backslashes. The Go file remover deletes exact tracked paths, so shared directories are also supported.

## Model-specific path generators

The `Directory` method receives the media item, so you can choose a layout based on `media.OwnerType`.

## Moving files when a media item is updated

Changing the generator does not move existing files. Unlike PHP's `moves_media_on_update` option, Go requires an explicit `Copy` or `Move` action when the storage layout changes.
