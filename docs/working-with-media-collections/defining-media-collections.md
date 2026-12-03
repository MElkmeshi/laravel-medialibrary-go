---
title: Defining media collections
weight: 2
---

A media collection can do more than group files by name. Define collections in a profile to choose a disk, accept certain files or keep only one file:

```go
func configureCollections(cfg *medialibrary.Config) {
    cfg.Profiles["user"] = medialibrary.StaticProfile{
        MediaCollections: []medialibrary.Collection{{
            Name: "avatar",
            Disk: "public",
            OnlyKeepLatest: 1,
            AcceptsMIMETypes: []string{"image/jpeg", "image/png"},
            FallbackURLs: map[string]string{"": "/anonymous.jpg", "thumb": "/anonymous-thumb.jpg"},
        }},
    }
}
```

## Getting registered media collections

Call `profile.Collections(owner)` to get the registered collections.

## Defining a fallback URL or path

When a collection is empty, `FirstURL` and `FirstPath` return its fallback. Set `FallbackURLs` or `FallbackPaths` with conversion names as keys. Use `""` for the original file's fallback. Without a fallback, these methods return an empty string.

## Only allowing certain files in a collection

Use `AcceptsFile func(Media) bool` to decide whether a file should be added. Returning false rejects the file with `ErrRejected`.

## Only allowing certain MIME types in a collection

Set `AcceptsMIMETypes`, as shown above, to accept only those MIME types.

## Using a specific disk

Set `Disk` to store the collection's files on a specific disk. You can override this when adding a file by passing a disk to `ToMediaCollection`. Use `ConversionsDisk` to store converted images on another disk.

## Single file collections

Set `OnlyKeepLatest: 1` for an avatar or another single-file collection. The previous item is removed only after the new item has been stored.

## Limited file collections

Set `OnlyKeepLatest` to the number of files you want to keep. Adding another file removes the oldest one. Zero means unlimited.

## Registering media conversions

Set `Collection.Conversions` to a function returning conversions for the media item. These are added to the profile's conversions.

## Generating responsive images

Set `Responsive: true` to generate responsive variants of every supported original added to this collection. Set `Conversion.Responsive` to generate variants of a particular conversion instead.
