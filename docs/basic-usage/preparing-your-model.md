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

Integer and string primary keys work. `medialibrary.AddMedia(ctx, &article, path)` derives the primary key and native morph name. A zero key is rejected. A custom route key, such as a slug, does not replace the primary key. `MorphName` is optional and defaults to Laravel's singular snake-case model name. Set it explicitly to keep a stable alias when renaming a type.

Go does not have PHP's `InteractsWithMedia` trait. Use plain relationship fields and `model.Load`, `model.Related` or eager loading. Register `Article{}` in `laravel.Options.Morphs` to load the inverse `Media.Owner` relationship with `model.Load(ctx, &media, "owner")`.

For custom stores or named connections, call `medialibrary.OwnerOf(&article)` and pass the result to a configured library handle. The package does not intercept your model's deletion. Call `ClearMediaCollection(ctx, owner, "*")` as part of your model-deletion action or hook.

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

Register the profile with `cfg.Profiles["article"] = ArticleProfile{}`. Profiles must be safe for concurrent requests. Workers call them again using the saved media, not a serialized request or model pointer.
