---
title: Preparing your model
weight: 1
---

Any saved model can have media. Identify it with an `Owner` containing a stable type alias and the model's ID as a string:

```go
owner := medialibrary.Owner{Type: "article", ID: strconv.FormatInt(article.ID, 10)}
```

UUID and string IDs work without a separate schema. Use a stable alias rather than a Go struct name so refactoring a type does not orphan its media.

Go does not have PHP's `InteractsWithMedia` trait. Obtain the app-scoped service with `medialibrary.From(ctx)` and pass the owner explicitly. The package does not intercept your model's deletion. Call `ClearMediaCollection(ctx, owner, "*")` as part of your model-deletion action or hook.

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
