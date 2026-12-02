---
title: Using image generators
weight: 1
---

Image generators turn a source file into image bytes before conversions are applied. The default generators support raster images, SVGs, PDFs and videos. Detection uses the stored MIME type and filename extension. An unsupported source is still stored, but conversions are skipped.

## Images

JPEG, PNG, GIF, WebP, AVIF, TIFF, HEIC, HEIF and BMP depend on your ImageMagick build. Animated inputs use their first frame. SVG decoding also requires the corresponding ImageMagick delegate and policy permissions.

## PDF

PDF thumbnails require Ghostscript and ImageMagick PDF decoding. Set `Conversion.PDFPage` to select a one-based page number. Zero selects page 1. `PDFGenerator` exposes the ImageMagick binary path and timeout.

## Video

Video thumbnails require `ffmpeg` and `ffprobe`. Set `Conversion.VideoSecond` to choose a frame. Negative values clamp to zero. A value beyond the duration selects a frame in the final second rather than seeking to an empty end-of-file position.

`VideoGenerator` exposes both executable paths, timeout and thread count. It uses the released Temporary Directory Go package to stage the bounded source and removes that directory after processing.

## Customizing generators

Set the default processor's `Generators` list. `DefaultGenerators()` returns a new list you can extend. Generators are tried in order, and the first supported one wins. Put a more specific generator before a general one. See [creating a custom image generator](creating-a-custom-image-generator.md).

External commands inherit the caller's context and use argument arrays, not a shell. Restrict codecs and process resources when processing untrusted uploads.
