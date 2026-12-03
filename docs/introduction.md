---
title: Introduction
weight: 1
---

This package associates files of any kind with Laravel Go models through a fluent API.

Here are a few quick examples:

```go
func attachImage(ctx context.Context, article *Article) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, "/path/to/image.jpg").
        ToMediaCollection(ctx, "images")
}
```

Import `context` and `github.com/spatie/laravel-medialibrary-go`. `Article` is your saved Laravel Go model. See [preparing your model](basic-usage/preparing-your-model.md).

It can also handle uploads straight from a request:

```go
func attachUpload(ctx context.Context, article *Article, file *multipart.FileHeader) (medialibrary.Media, error) {
    return medialibrary.AddMediaFromUpload(ctx, article, file).
        ToMediaCollection(ctx, "images")
}
```

Import `mime/multipart` for this example.

Want to store large files on another filesystem? No problem:

```go
func attachDownload(ctx context.Context, article *Article, path string) (medialibrary.Media, error) {
    return medialibrary.AddMedia(ctx, article, path).
        ToMediaCollection(ctx, "downloads", "s3")
}
```

File storage is handled by Laravel's filesystem, so you can plug in any disk you've configured.

The package can also generate derived images such as thumbnails for images, videos and PDFs. Once you've [defined a conversion](converting-images/defining-conversions.md), you can fetch it like this:

```go
func thumbnailURL(ctx context.Context, media medialibrary.Media) (string, error) {
    return medialibrary.From(ctx).URL(ctx, media, "thumb")
}
```

Media Library Pro's PHP, Blade, Vue and React upload components are not included in this Go package.
