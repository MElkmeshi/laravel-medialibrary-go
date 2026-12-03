---
title: Troubleshooting
weight: 8
---

## Images return 404 on the public disk

Check the disk's public mount and the application's URL configuration. A disk-relative key is not a public URL. Use `Library.URL` rather than concatenating a local filesystem path.

## A converted image is unavailable right after upload

Conversions are queued by default. Run the worker and reload the media snapshot. `URL` returns `ErrConversion` until a derivative is recorded. Use `AvailableConversion("thumb")` to fall back to the original, or configure synchronous execution when the result must be ready before returning.

## Original files disappear after adding media

`AddMedia` and `AddMediaFromDisk` move the source by default. Chain `PreservingOriginal()` to keep it. Removal waits for the outermost transaction's commit.

## A transaction rolled back but a storage file remains

The filesystem does not participate in database rollback. Source files are preserved on rollback, but a completed destination write can remain unreferenced. See [cleaning up media](advanced-usage/cleaning-up-media.md) for dedicated-prefix orphan scans and their safety requirements.

## PDF thumbnails fail

Check that Ghostscript is installed and ImageMagick's `policy.xml` permits the PDF decoder. Do not loosen the policy globally without reviewing the security impact. A custom `PDFGenerator` can select another binary path and timeout.

## A custom model or job is not used

Configure `Store` and matching `Migrations` explicitly. For jobs, both the prototype and factory must use your type. Registering another service with the same Go type does not override Laravel Go v0.1.0's first service registration.

## Queued work reads the wrong tenant

Use `OnConnection("tenant")` before attaching or regenerating. The connection name then travels in the job payload. A request-only database context cannot automatically become worker state. Replacement jobs must honor `JobPayload.Connection`.

## Saving returns ErrConflict

Another writer changed the media after your snapshot was read. Reload it and reapply the intended metadata change. Do not blindly retry a stale snapshot. Serialize regeneration, rename and deletion per media ID because database revision checks do not make storage writes atomic.
