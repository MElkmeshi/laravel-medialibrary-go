---
title: Ordering media
weight: 6
---

Media is returned by `Order`, then ID. New items follow the largest order in their collection. `FileAdder.SetOrder` selects an initial order explicitly.

To reorder existing items:

```go
err := library.SetOrder(ctx, owner, "images", []int64{third.ID, first.ID, second.ID}, 1)
```

The final argument is the starting order. The example assigns 1, 2 and 3. Every ID must belong to that owner and collection, and duplicates are rejected. The changes run in one database transaction.

You can also change `media.Order` and call `Save`. Collection retention uses primary-key age, not this display order.
