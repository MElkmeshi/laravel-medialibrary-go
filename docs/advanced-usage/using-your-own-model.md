---
title: Using your own model
weight: 4
---

The default native Laravel model is `Record`. Embed it in your own model to add columns, hooks or a custom table:

```go
type Media struct {
    medialibrary.Record
    Credit string `json:"credit"`
}

func (Media) TableName() string { return "custom_media" }

func (m *Media) Creating(ctx context.Context) error {
    m.Credit = "Photo archive"
    return nil
}
```

Configure the actual model adapter and matching migration:

```go
cfg.Store = medialibrary.NewModelStore(func(m *Media) *medialibrary.Record {
    return &m.Record
})
cfg.Migrations = []db.Migration{{Name: "create_custom_media", Run: func(ctx context.Context) error {
    if err := medialibrary.CreateTable(ctx, "custom_media"); err != nil {
        return err
    }
    return schema.Alter(ctx, "custom_media", func(t *schema.Blueprint) {
        t.String("credit")
    })
}}}
```

The adapter uses your real model type for create, save, lookup, ordered queries and deletion. Extra fields and hooks are retained. Workers and maintenance commands use the same configured store. Read extra fields through Laravel's `model.Find[Media]` when needed.

To use a different persistence system, implement `Store`. Respect its ordering and `ErrConflict` contract. `Media` is the public snapshot exchanged with processors and strategies, not a replacement for the underlying application's custom model.

Do not register a second `*Library` service to replace this configuration. Laravel Go v0.1.0 returns the first matching registered service. Supply extension points through `New` instead.
