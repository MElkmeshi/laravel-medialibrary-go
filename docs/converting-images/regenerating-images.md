---
title: Regenerating images
weight: 4
---

When you change a conversion, existing files are not regenerated until you request it:

```sh
laravel media-library:regenerate
laravel media-library:regenerate --model=article --only=thumb,banner
laravel media-library:regenerate --ids=1,7 --only-missing
laravel media-library:regenerate --starting-from-id=100 --queue-all
laravel media-library:regenerate --with-responsive-images --dry-run
```

Use `--collection` and `--disk` to filter originals. `--starting-from-id` resumes strictly after that media ID. `--dry-run` prints selected IDs without changing files. Production maintenance requires `--force` unless it is a dry run.

`--only-missing` checks both generated metadata and storage existence. `--queue-all` overrides synchronous conversion settings. `--with-responsive-images` also regenerates the original's responsive variants.

You can also call the library directly:

```go
return library.Regenerate(ctx, media.ID, []string{"thumb"}, true, false)
```

Or regenerate all media:

```go
return library.RegenerateAll(ctx, nil, false, true)
```

The boolean arguments are `onlyMissing` and `queueAll`. Empty conversion names select every current conversion. Bulk operations walk bounded, ID-ordered pages and work with custom stores.

Run regeneration jobs serially per media ID. Concurrent regeneration, rename and deletion of the same media are not an atomic filesystem operation. Metadata uses revision checks, but those checks cannot undo a file another worker has already overwritten.
