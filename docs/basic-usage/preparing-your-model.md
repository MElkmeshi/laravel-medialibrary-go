---
title: Preparing your model
weight: 1
---

Any saved model can have media. Declare a Laravel Go relationship on the model:

```go
type Article struct {
    ID int64
    Media []medialibrary.Media `model:"morph_many,name=owner"`
}

func (Article) MorphName() string { return "article" }
```

That's all you need to start attaching files to your saved model. `MorphName` is optional and defaults to Laravel's singular snake-case model name.

Go does not have PHP's `InteractsWithMedia` trait. Use plain relationship fields and `model.Load`, `model.Related` or eager loading. Register `Article{}` in `laravel.Options.Morphs` to load the inverse `Media.Owner` relationship with `model.Load(ctx, &media, "owner")`.

The package does not automatically delete attachments when you delete the owner. Call `ClearMediaCollection(ctx, owner, "*")` as part of your model-deletion action or hook.

To register collections and conversions, set `Config.Profiles[owner.Type]`. Use `StaticProfile` for fixed rules, or implement `Profile` for rules that depend on an owner or media item:

```go
type ArticleProfile struct{}

func (ArticleProfile) Collections(owner medialibrary.Owner) []medialibrary.Collection {
    return []medialibrary.Collection{{Name: "images"}}
}

func (ArticleProfile) Conversions(media medialibrary.Media) []medialibrary.Conversion {
    return []medialibrary.Conversion{{Name: "thumb", Width: 368}}
}
```

Register the profile with `cfg.Profiles["article"] = ArticleProfile{}`. Workers use the same profile to generate conversions.
