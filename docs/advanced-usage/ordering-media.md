---
title: Ordering media
weight: 6
---

Media Library tracks item order automatically. New items are appended to the end by default, from oldest to newest.

To reorder existing items:

```go
func reorder(ctx context.Context, owner medialibrary.Owner, first, second, third medialibrary.Media) error {
    return medialibrary.From(ctx).SetOrder(ctx, owner, "images", []int64{third.ID, first.ID, second.ID}, 1)
}
```

The final argument is the starting order. The example assigns 1, 2 and 3. Every ID must belong to that owner and collection.

Set an item's initial order with `FileAdder.SetOrder`. You can also change `media.Order` and call `Save`.
