---
title: Customising database connections
weight: 13
---

## Media model connection

By default, media uses the database connection carried by the caller's context. Select a named Laravel connection explicitly when media and its queued work belong elsewhere:

```go
library := medialibrary.From(ctx).OnConnection("tenant")
owner, err := medialibrary.OwnerOf(&article)
if err != nil {
    return err
}
media, err := library.AddMedia(owner, pathToFile).ToMediaCollection(ctx, "images")
```

`OnConnection` returns another handle, not a mutation of the app-scoped service. Its name is persisted in the media snapshot and included in queued job payloads. Default paths include the connection name to isolate equal IDs across databases.

Configure the named connection and migrate its media table before using it. For an application-wide choice, set `Config.Connection`. Custom stores must use the context's selected connection so transaction boundaries stay consistent.

`Config.Connection` selects runtime persistence, not the migration runner. Run migrations against the same named connection explicitly. For example, register a host command that runs `db.Migrator{DB: db.From(db.Connection(ctx, "tenant")), Migrations: medialibrary.DefaultConfig().Migrations}.Migrate(ctx)`. Custom models must supply their matching migrations instead. Do not wrap a default-connection migration callback in another connection because that separates schema changes from the migration ledger's transaction.

## Parent model connection

The model-first functions derive the primary key and morph name, not a database connection. `OwnerOf` also returns only an identity. Choose the library handle in your tenant-aware application action.

Use `db.Transaction(db.Connection(ctx, "tenant"), ...)` for an outer tenant transaction and pass its callback context to the library. It retains an active transaction on the selected connection. Do not only change the request database context for asynchronous processing, because an arbitrary context is not serialized into a queue job.

Replacement jobs receive `JobPayload.Connection` and must select that connection too. See the [conversion API](../api/defining-conversions.md).
