---
title: Optimizing converted images
weight: 3
---

The default processor optimizes converted files using [spatie/image-optimizer-go](https://github.com/spatie/image-optimizer-go). Optimization removes metadata and can reduce file size. It never changes your original.

Install the external optimizer binaries needed for your output formats. Configure a different optimizer through the default processor's `Optimizer` field. The contract is `Optimize(context.Context, string) error`, where the path is a temporary encoded output file.

Set `Conversion.NonOptimized = true` to skip optimization for one conversion. Responsive JPEG variants skip optimization to avoid repeatedly running an external chain for every width.

Optimizer failures are returned to synchronous callers or cause queued work to retry. Missing optional executables follow the optimizer chain's configured policy. Configure strictness deliberately rather than assuming that a conversion implies an optimizer was installed.

The default chain logs tool failures and continues, matching PHP. Set `chain.Throws = true` to make those failures stop a conversion. Cancellation always propagates. For example:

```go
chain := imageoptimizer.NewChain(imageoptimizer.Jpegoptim.WithOptions("--strip-all"))
chain.Throws = true
processor := medialibrary.NewDefaultProcessor()
processor.Optimizer = chain
```

`imageoptimizer` imports `github.com/spatie/image-optimizer-go`. Configure the processor through `Config.Processor`. Intermediate pixels are never optimized. The final encoded file is staged in a temporary directory and cleaned up after the optimizer returns.
