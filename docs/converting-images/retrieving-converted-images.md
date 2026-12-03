---
title: Retrieving converted images
weight: 2
---

Use the conversion's name to retrieve its URL, disk path or stream:

```go
url, err := library.URL(ctx, media, "thumb")
disk, key, err := library.Path(media, "thumb")
stream, err := library.ReadStream(ctx, media, "thumb")
```

Conversions are queued by default. Until the worker records a generated conversion, these methods return `ErrConversion`. The Go port does not return a speculative URL for a file that does not exist yet.

Check `media.HasGeneratedConversion("thumb")`, or choose an available derivative and fall back to the original:

```go
name := media.AvailableConversion("small", "thumb")
url, err := library.URL(ctx, media, name)
```

The first generated conversion in your list wins. An empty result means the original. Reload the media with `Find` after a worker finishes. The generated flag describes saved metadata, not a live storage existence check.
