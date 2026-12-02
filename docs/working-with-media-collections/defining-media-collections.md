---
title: Defining media collections
weight: 2
---

A media collection can do more than group files by name. Define collections in `Profile.Collections` or `StaticProfile.MediaCollections` to configure validation, disks, fallbacks, retention and conversions:

```go
cfg.Profiles["user"] = medialibrary.StaticProfile{
    MediaCollections: []medialibrary.Collection{{
        Name: "avatar",
        Disk: "public",
        OnlyKeepLatest: 1,
        AcceptsMIMETypes: []string{"image/jpeg", "image/png"},
        FallbackURLs: map[string]string{"": "/anonymous.jpg", "thumb": "/anonymous-thumb.jpg"},
    }},
}
```

## Getting registered media collections

Keep your profile instance and call `profile.Collections(owner)` to inspect its registrations. Collections may depend on the actual owner ID. Startup does not invoke profiles with a fabricated owner.

## Defining a fallback URL or path

`FirstURL` and `FirstPath` return the conversion's fallback when the collection is empty. If none is configured for that conversion, they use the `""` fallback. With no fallback they return an empty string. `FallbackPaths` contains application paths, and `FirstPath` returns an empty disk for a fallback.

## Only allowing certain files in a collection

Use `AcceptsFile func(Media) bool` for a custom predicate. The pending media includes its owner, filename, MIME type and size. Return false to reject it with `ErrRejected`. Use `AcceptsMIMETypes` when checking only MIME types.

## Using a specific disk

`Disk` selects the original disk. An explicit disk passed to `ToMediaCollection` overrides it. `ConversionsDisk` selects the disk for conversions and responsive images. Per-upload `StoringConversionsOnDisk` overrides that setting.

## Single file collections

Set `OnlyKeepLatest: 1` for an avatar or another single-file collection. The previous item is removed only after the new item has been stored.

## Limited file collections

Set `OnlyKeepLatest` to a positive number to retain that many items. The oldest IDs are removed first, independently of custom display ordering. Zero means unlimited.

## Registering media conversions

Set `Collection.Conversions` to a function returning conversions for the media item. Those conversions join the owner profile's conversions. Names must be unique across both lists.

## Generating responsive images

Set `Responsive: true` to generate responsive variants of every supported original added to this collection. Set `Conversion.Responsive` to generate variants of a particular conversion instead.
