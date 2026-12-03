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
func configureModel(cfg *medialibrary.Config) {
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
}
```

Read extra fields through Laravel's `model.Find[CustomMedia]`. Declare `[]CustomMedia` on the owner relationship to load those fields too.

## Customizing lifecycle hooks

Use native model hooks such as `Creating`, shown above, to customize the media lifecycle.

## JSON serialization

Media slices use ordinary Go JSON serialization. There is no Media Library Pro UUID-keyed collection format.

For an existing v0.1.0 custom table, keep its released migration and append a migration calling `medialibrary.UpgradeTable(ctx, "custom_media")`. See [upgrading](../upgrading.md).
