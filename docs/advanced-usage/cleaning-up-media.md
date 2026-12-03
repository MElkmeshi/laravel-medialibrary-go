---
title: Cleaning up media
weight: 14
---

Remove files and records through the library so both sides are maintained:

```go
return library.Delete(ctx, media.ID)
```

To clear a collection while keeping selected media:

```go
return library.ClearMediaCollection(ctx, owner, "images", keepID)
```

The optional IDs are retained. Pass `"*"` to clear all collections for an owner. Your application's model-deletion action must call this explicitly.

## Removing deprecated conversions

```sh
laravel media-library:clean --dry-run
laravel media-library:clean --model=article --collection=images
```

This removes tracked derivatives whose conversion no longer exists in the current profile. It does not remove originals. Use `--ids`, `--disk` and `--starting-from-id` to narrow a selection.

## Removing orphaned files

Database transactions cannot roll back a completed filesystem write. An outer rollback or a failed post-commit deletion can leave unreferenced files. To scan for them, configure a dedicated nonempty `Config.Prefix` owned only by this media library, then inspect a dry run:

```sh
laravel media-library:clean --orphans --disk=public --dry-run
```

Orphan scans only support disk filtering. They compare all current media references before selecting untracked files below the dedicated prefix. Never point this at a prefix shared with another database, application or storage owner. Pause writers during an orphan cleanup, because a file may be written before its database record commits.

## Clearing media in bulk

`laravel media-library:clear --model=article --collection=images --dry-run` prints selected IDs. Remove `--dry-run` to delete them. Production maintenance requires `--force`. All three commands walk bounded ID-ordered pages and use the configured store.
