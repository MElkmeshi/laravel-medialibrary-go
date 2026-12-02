---
title: Using your own width calculator
weight: 2
---

By default, Media Library predicts file sizes in 30 percent steps and stops before a variant would be smaller than 10 KiB or narrower than 20 pixels. The original width is always included for valid dimensions.

Replace `Config.Widths` to choose your own widths:

```go
cfg.Widths = func(size int64, width, height int) []int {
    widths := []int{width}
    if width > 640 {
        widths = append(widths, 640)
    }
    if width > 320 {
        widths = append(widths, 320)
    }
    return widths
}
```

Return unique positive widths no larger than the input image. The input size is the source's encoded byte length. `FileSizeOptimizedWidths` is exported if your calculator should reuse the default policy.
