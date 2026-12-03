---
title: Retrieving media
weight: 3
---

Once files are associated with your model, use Laravel's relationship API:

```go
err := model.Load(ctx, &article, "media")
items, err := model.Related[medialibrary.Media](&article, "media").
    WhereEq("collection_name", "images").OrderBy("order_column").OrderBy("id").Get(ctx)
articles, err := model.Query[Article]().With("media").Get(ctx)
```

The declared relationship includes every collection. Filter and order it explicitly when needed. Register owner models in `laravel.Options.Morphs` to load `Media.Owner`.

The low-level library remains available for custom stores and collection convenience methods. Derive `owner` with `medialibrary.OwnerOf(&article)` and check its error:

```go
items, err := library.GetMedia(ctx, owner, "images")
first, err := library.First(ctx, owner, "images")
last, err := library.Last(ctx, owner, "images")
exists, err := library.HasMedia(ctx, owner, "images")
```

`GetMedia` returns an empty slice when no media exists. `First` and `Last` return `fs.ErrNotExist`. Pass `"*"` to select every collection. An empty collection name selects `default`.

```go
url, err := library.URL(ctx, media, "")
disk, key, err := library.Path(media, "")
stream, err := library.ReadStream(ctx, media, "")
```

Close the stream when finished. A path is a disk-relative key, not a local OS filename. Pass a conversion name instead of `""` to select a derivative.

`TemporaryURL` uses the selected disk's temporary-URL support. Unsupported disks return an error. Set `VersionURLs` to append the media update timestamp as `?v=...` to ordinary generated URLs.

`Media` contains the name, filename, MIME type, size, owner, custom properties and generated paths. Change display metadata and call `Save`. Use `Rename` to change physical filenames. Stale saves return `ErrConflict` instead of overwriting newer metadata.

`Delete` removes one association and its tracked files. `ClearMediaCollection` removes a collection and accepts IDs to retain. Deletion removes exact paths, never every file in a shared directory.
