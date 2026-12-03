---
title: Using your own width calculator
weight: 2
---

When generating responsive images, Media Library calculates a set of target widths first. Set `Config.Widths` to choose the calculator.

## The default calculator

By default, `FileSizeOptimizedWidths` picks widths so each variation is roughly 70 percent of the previous file's size. It stops before a variant would be smaller than 10 KiB or narrower than 20 pixels. Larger images get more variations than smaller ones.

## Using your own width calculator

If you need fixed breakpoints or your own formula, replace `Config.Widths`:

```go
func configureWidths(cfg *medialibrary.Config) {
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
}
```

Return unique positive widths no larger than the input image. The `size` argument is its encoded size in bytes.
