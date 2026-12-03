---
title: Overriding default filesystem behavior
weight: 10
---

Media Library uses Laravel Go's storage disks for adding, copying, renaming and deleting files. Register a custom Laravel filesystem driver if you need to change how those operations work.

For smaller changes, use `Config.Paths`, `FileName`, `ResponsiveFileName`, `URL`, `Downloader` or `RemoveFiles` instead. Generally speaking, you only need to replace the filesystem itself for a new storage backend.
