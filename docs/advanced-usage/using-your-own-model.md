---
title: Using your own model
weight: 4
---

The default native Laravel model is `medialibrary.Media`. Embed it in your own model to add columns, hooks or a custom table:

```go
type CustomMedia struct {
    medialibrary.Media
    Credit string `json:"credit"`
}

func (CustomMedia) TableName() string { return "custom_media" }

func (m *CustomMedia) Creating(ctx context.Context) error {
    m.Credit = "Photo archive"
    return nil
}
```

Configure the actual model adapter and matching migration:

```go
cfg.Store = medialibrary.NewModelStore(func(m *CustomMedia) *medialibrary.Media {
    return &m.Media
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

The adapter uses your real model type for create, save, lookup, ordered queries and deletion. Extra fields and hooks are retained. Workers and maintenance commands use the same configured store. Read extra fields through Laravel's `model.Find[CustomMedia]` when needed. Declare `[]CustomMedia` on the owner relationship to load those fields too.

To use a different persistence system, implement `Store`. Respect its ordering and `ErrConflict` contract. Operations exchange the embedded `medialibrary.Media` fields with processors and strategies.

For an existing v0.1.0 custom table, retain its released migration and append a migration calling `medialibrary.UpgradeTable(ctx, "custom_media")`. Do not replace the old migration with the new schema. See [upgrading](../upgrading.md).

Do not register a second `*Library` service to replace this configuration. Laravel Go v0.1.0 returns the first matching registered service. Supply extension points through `New` instead.
