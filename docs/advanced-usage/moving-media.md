---
title: Moving media
weight: 7
---

Move media to another model, collection or disk:

```go
moved, err := library.Move(ctx, media.ID, anotherOwner, "new-collection", "s3")
```

`Move` creates a fresh record with a new ID and UUID, retains the name, custom properties and media-specific manipulations, and generates the destination profile's conversions. It deletes the original association only after the copy succeeds.

## Copying media

Use `Copy` to retain the original association:

```go
copied, err := library.Copy(ctx, media.ID, anotherOwner, "images", "public",
    func(adder *medialibrary.FileAdder) {
        adder.UsingFileName("renamed.jpg").WithResponsiveImages()
    },
)
```

Both methods accept optional callbacks to customize the pending upload. They operate within the library's selected database connection. Cross-database moves require an application action coordinating two library handles and their independent transactions.

Use `Rename(ctx, id, filename)` when only the original's filename should change. Existing conversion paths stay valid. A rename refuses an existing destination. As with all custom paths, serialize writers that could choose the same destination.
