---
title: Moving media
weight: 7
---

Move media to another model, collection or disk:

```go
func moveFile(ctx context.Context, media medialibrary.Media, anotherModel *Article) (medialibrary.Media, error) {
    owner, err := medialibrary.OwnerOf(anotherModel)
    if err != nil {
        return medialibrary.Media{}, err
    }
    return medialibrary.From(ctx).Move(ctx, media.ID, owner, "new-collection", "s3")
}
```

`Move` creates a fresh record with a new ID and UUID, retains the name, custom properties and media-specific manipulations, and generates the destination profile's conversions. It deletes the original association only after the copy succeeds.

## Copying media

Use `Copy` to retain the original association:

```go
func copyFile(ctx context.Context, media medialibrary.Media, anotherOwner medialibrary.Owner) (medialibrary.Media, error) {
    return medialibrary.From(ctx).Copy(ctx, media.ID, anotherOwner, "images", "public",
        func(adder *medialibrary.FileAdder) {
            adder.UsingFileName("renamed.jpg").WithResponsiveImages()
        },
    )
}
```

Both methods accept optional callbacks to customize the file before saving. They operate within the library's selected database connection.
