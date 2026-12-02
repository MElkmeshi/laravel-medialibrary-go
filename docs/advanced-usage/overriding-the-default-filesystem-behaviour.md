---
title: Overriding default filesystem behavior
weight: 10
---

Media Library delegates file operations to Laravel Go's storage subsystem. Register a custom Laravel filesystem driver to change how reads, writes, copies or deletions behave. The package does not introduce a second filesystem registry.

For narrower changes, use `Config.Paths`, `FileName`, `ResponsiveFileName`, `URL`, `Downloader` or `RemoveFiles`. Those strategies are used by ingestion, workers, downloads and maintenance at their corresponding boundaries.

A custom disk must honor context cancellation and the framework's error contracts. Do not return success for a partial write. Filesystem changes and database transactions are not one atomic operation, so account for storage failure and cleanup in your application.
