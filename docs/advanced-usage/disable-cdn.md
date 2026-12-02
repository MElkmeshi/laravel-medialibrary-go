---
title: Disable CDN
weight: 12
---

There is no separate CDN toggle in the Go package. URLs come from the configured Laravel disk or `Config.URL` callback.

To bypass a CDN for one response, stream through an authorized `Download` handler or build an application-origin URL using your own route. `ReadStream` reads from storage directly and does not make a public CDN request.

If the application needs both origin and CDN URLs, keep that policy in an explicit URL function rather than mutating shared configuration during a request.
