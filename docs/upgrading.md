---
title: Upgrading
weight: 5
---

The first Go release is `v0.1.0`. Later releases advance the patch version only, including deliberate breaking changes. Read the changelog and matching repository docs before upgrading.

## Upgrading from v0.1.0 to v0.1.1

- `Media` is now the native model. Replace embedded `Record` with `medialibrary.Media`, and return `&m.Media` from `NewModelStore` callbacks.
- Declare owner relationships as `Media []medialibrary.Media` with `model:"morph_many,name=owner"`. Use package functions such as `AddMedia(ctx, &article, path)`, then load through Laravel's model API.
- `Media.Owner` is the inverse polymorphic relationship. Use `OwnerType`, `OwnerID` or `Identity()` for the low-level identity. Register your owner types in `laravel.Options.Morphs` before loading the inverse.
- Metadata maps use `JSONMap[V]`, which supports ordinary indexing and native JSON database columns. Most map literals and assignments remain unchanged.
- Back up your database, deploy the new code and run `laravel migrate` before serving requests or restarting workers. The new forward migration copies existing JSON metadata into native columns and drops the old `data` column. IDs, ownership, order, revisions and timestamps are retained. Stop old workers during the upgrade because they still expect `data`.
- For custom tables, retain existing migrations and add a new migration calling `UpgradeTable(ctx, "custom_media")`. New custom tables use `CreateTable`.
- `ImageHTML` uses the overridable native `media-library::image` view. It keeps the attribute allowlist and escapes attribute values. Custom URL strategies must return safe application URLs.

## Differences from PHP

- Register the package explicitly. There is no Composer discovery or facade.
- Use native relationship fields and saved model pointers rather than embedding a PHP trait. Unsaved model attachments and implicit parent-deletion observers are not implemented.
- Define replaceable profiles, stores, native model hooks and job factories in startup configuration.
- The media table has native metadata columns and indexed identity/order fields. Existing PHP media tables are not read automatically. Plan a separate data and storage migration.
- Native Laravel Go migrations are forward-only. There is no publish-config or rollback command from this package.
- Jobs carry IDs, names and an explicit connection, then re-read current profiles. There is no deferred-after-response conversion mode.
- Missing conversions return `ErrConversion` instead of a speculative URL.
- `Path` returns a disk and relative key, not an OS path. Native disk drivers own temporary URLs and remote storage.
- JSON media lists use ordinary Go slice encoding. There is no Media Library Pro UUID-keyed collection format or temporary-upload session support.
- HTML rendering uses an overridable Go template and does not inject inline JavaScript. Your component owns progressive sizing.
- Filesystem writes and database changes are not distributed transactions. Sources and deletion are commit-aware, and dedicated-prefix cleanup handles unreferenced files.
- Serial execution per media ID is required for concurrent conversion, rename and deletion. Custom path generators must prevent file collisions.

The PHP package remains the behavior reference. The Rust port informed exact-file deletion, custom-model persistence and worker coverage, but is not a compatibility layer.

The initial port used [PHP source a86d55f](https://github.com/spatie/laravel-medialibrary/tree/a86d55f3f3fd8088fdb93e030080c7300097b44e) and [Rust reference 516bcb5](https://github.com/spatie/laravel-medialibrary-rust/tree/516bcb583018753689a8c5a0bebf2f654fae0aee). Image Go, Image Optimizer Go and Temporary Directory Go are released dependencies, not copied implementations.
