---
title: Using a custom file removal strategy
weight: 5
---

The default strategy removes the original and every tracked conversion and responsive image. It deletes exact files, not directories, so another media item's files in a shared directory survive.

This matches PHP's `FileBaseFileRemover`. You do not need to select a different remover for shared directories.

## Writing your own file remover

Replace `Config.RemoveFiles` with a `func(context.Context, Media) error` to use another removal policy, such as archiving files instead of deleting them. Your function is responsible for the original, conversions and responsive images.

The callback runs after the database transaction commits. Return cleanup errors so Laravel can report them. See [cleaning up media](cleaning-up-media.md) to recover orphaned files.
