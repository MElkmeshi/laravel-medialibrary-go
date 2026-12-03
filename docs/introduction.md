---
title: Introduction
weight: 1
---

Media Library associates files with Laravel Go models. It stores originals on your configured disks and can generate conversions and responsive images.

```go
media, err := medialibrary.AddMedia(ctx, &article, "/path/to/image.jpg").
    ToMediaCollection(ctx, "images")
```

`article` is a saved native Laravel Go model. Declare `Media []medialibrary.Media` with the `model:"morph_many,name=owner"` tag, then load attachments with `model.Load(ctx, &article, "media")`. The package derives the primary key and morph name rather than requiring a manually assembled identity.

The original is written to the configured disk during attachment. The local source is removed after the database transaction commits. Use `PreservingOriginal()` to keep it.

Start with [requirements](requirements.md) and [installation](installation-setup.md), then [prepare your model](basic-usage/preparing-your-model.md).

This is a Go port of the open source PHP package, not a bridge to a PHP application. It uses `go.laravel.com v0.1.0`, native model relationships, jobs, filesystem drivers and overridable views. There is no trait, facade or Composer discovery. Media Library Pro upload components and temporary-upload sessions are not part of this package.

The documentation keeps the PHP package's chapter hierarchy. Go-specific changes and operational limits are described on the relevant pages and in [upgrading](upgrading.md).
