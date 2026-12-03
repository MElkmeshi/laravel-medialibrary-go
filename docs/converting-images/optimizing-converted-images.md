---
title: Optimizing converted images
weight: 3
---

The default processor optimizes converted files using [spatie/image-optimizer-go](https://github.com/spatie/image-optimizer-go). Optimization removes metadata and can reduce file size. It never changes your original.

Install the [optimizer binaries](https://spatie.be/docs/image-optimizer-go/v1/installation-and-setup) needed for your output formats.

Set `Conversion.NonOptimized = true` to skip optimization for one conversion. Responsive JPEG variants skip optimization to avoid repeatedly running an external chain for every width.

To customize the optimizers, set the default processor's `Optimizer` field. The default chain logs failures and continues. Set `Throws` to make those failures stop a conversion:

```go
func configureOptimizer(cfg *medialibrary.Config) {
    chain := imageoptimizer.NewChain(imageoptimizer.Jpegoptim.WithOptions("--strip-all"))
    chain.Throws = true
    processor := medialibrary.NewDefaultProcessor()
    processor.Optimizer = chain
    cfg.Processor = processor
}
```

Here `imageoptimizer` imports `github.com/spatie/image-optimizer-go`.

## Which tools do what?

Media Library picks the right optimizer for each image format automatically. Customize the arguments with `WithOptions` when building your chain.

### JPGs

JPGs run through Jpegoptim with `-m85`, `--force`, `--strip-all` and `--all-progressive`. This sets quality to 85 percent, removes metadata and produces a progressive JPEG.

### PNGs

PNGs run through Pngquant with `--quality=85` and `--force`, then Optipng with `-i0`, `-o2` and `-quiet`.

### SVGs

SVGs are minified with SVGO's installed defaults. Unlike PHP's configuration, Go does not disable the ID cleanup plugin. Pass an SVGO configuration file if you need to preserve IDs.

### GIFs

GIFs run through Gifsicle with `-b` and `-O3` for in-place optimization at its highest compression level.

### WebP

WebP files run through cwebp with `-m 6`, `-pass 10`, `-mt` and `-q 90`.

### AVIF

AVIF files use avifdec and avifenc. See [the optimizer documentation](https://spatie.be/docs/image-optimizer-go/v1/which-tools-will-do-what#content-avifs) for the default encoder settings.
