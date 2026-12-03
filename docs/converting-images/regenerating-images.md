---
title: Regenerating images
weight: 4
---

When you change a conversion, existing files are not regenerated until you request it:

```sh
laravel media-library:regenerate
```

Pass `--dry-run` to print selected IDs without changing files. Do not regenerate, rename or delete the same media item concurrently.

## Limiting by model

Use `--model=article` to regenerate media attached to that model type. Use `--collection` or `--disk` to narrow the selection further.

## Specific media IDs

Pass a comma-separated list, such as `--ids=1,7`, to regenerate specific media items.

## Specific conversions

Use `--only=thumb,banner` to regenerate only those conversions.

## Missing conversions only

Pass `--only-missing` to skip conversions that are already generated and exist on disk.

## Including responsive images

Pass `--with-responsive-images` to also regenerate responsive variants of the original.

## Resuming from a specific ID

Use `--starting-from-id=100` to resume after that media ID. The starting ID itself is excluded.

## Queueing all conversions & running in production

`--queue-all` queues conversions even if they are configured to run synchronously. In production, pass `--force` unless this is a dry run:

```sh
laravel media-library:regenerate --queue-all --force
```

You can also regenerate a media item's conversions directly:

```go
func regenerateThumbnail(ctx context.Context, media medialibrary.Media) error {
    return medialibrary.From(ctx).Regenerate(ctx, media.ID, []string{"thumb"}, true, false)
}
```

The boolean arguments are `onlyMissing` and `queueAll`. An empty list of conversion names selects every conversion. `RegenerateAll` takes the same selection of names and booleans for all media items.
