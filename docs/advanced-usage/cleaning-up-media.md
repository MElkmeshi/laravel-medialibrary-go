---
title: Cleaning up media
weight: 14
---

Media Library ships with commands for cleaning up stale files and clearing collections, in addition to [regenerating images](../converting-images/regenerating-images.md).

## Cleaning deprecated conversions and orphaned files

When you remove a conversion from a profile, run `media-library:clean`:

```sh
laravel media-library:clean --dry-run
laravel media-library:clean --model=article --collection=images
```

This removes files for conversions that no longer exist in the current profile. It does not remove originals. Preview changes with `--dry-run`.

### Filtering by model, collection, or disk

Use `--model`, `--collection`, `--disk`, `--ids` and `--starting-from-id` to narrow the selection. The starting ID is excluded.

### Removing orphaned files

Unlike PHP's command, orphan scanning is opt-in with `--orphans`. Configure a dedicated, nonempty `Config.Prefix` used only by this media library, then preview the scan:

```sh
laravel media-library:clean --orphans --disk=public --dry-run
```

Orphan scans only support disk filtering. Never use a prefix shared with another application or database. Pause uploads during cleanup so a file written before its database record commits is not mistaken for an orphan.

## Clearing collections from the command line

Use `laravel media-library:clear --model=article --collection=images --dry-run` to preview clearing a collection. Remove `--dry-run` to delete the selected media and its files. Production maintenance requires `--force`.
