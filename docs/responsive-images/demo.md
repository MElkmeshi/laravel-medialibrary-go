---
title: Responsive images demo
weight: 5
---

Attach a large image with `WithResponsiveImages()`, run the queue worker, and reload the media. Render `ImageHTML` with a `sizes` value matching your layout.

Open your browser's Network panel, resize the viewport and inspect the image's `currentSrc`. The browser selects among the generated widths. Device pixel ratio and caching also affect its choice, so a narrower viewport does not guarantee a new request for a smaller file.

This package has no hosted Go-specific interactive demo. The PHP Media Library course illustrates the collection and responsive-image concepts, but its code examples use PHP rather than this Go API.
