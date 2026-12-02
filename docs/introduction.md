---
title: Introduction
weight: 1
---

Media Library associates files with Laravel Go models. It stores originals on your configured disks and can generate conversions and responsive images.

This port is not released yet. The default image processor and its documentation are pending Image Go's first release and integration with Image Optimizer Go v0.1.0. Current conversion tests use a custom `Config.Processor`. Do not treat the default-processor examples as a working released API yet.

```go
owner := medialibrary.Owner{Type: "article", ID: "42"}
media, err := medialibrary.From(ctx).AddMedia(owner, "/path/to/image.jpg").
    ToMediaCollection(ctx, "images")
```

The file is moved to the configured disk after the database transaction commits. Use `PreservingOriginal()` to keep the source.

Start with [requirements](requirements.md) and [installation](installation-setup.md), then [prepare your model](basic-usage/preparing-your-model.md).

This is a Go port of the open source PHP package, not a bridge to a PHP application. It uses `go.laravel.com v0.1.0`, explicit owner identities, native models, jobs and filesystem drivers. There is no trait, facade or Composer discovery. Media Library Pro upload components and temporary-upload sessions are not part of this package.

The documentation keeps the PHP package's chapter hierarchy. Go-specific changes and operational limits are described on the relevant pages and in [upgrading](upgrading.md).
