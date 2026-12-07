---
title: Upgrading
weight: 5
---

The first Go release is `v0.1.0`. Later releases advance the patch version only, including deliberate breaking changes. Read the changelog and matching repository docs before upgrading.

## Upgrading from v0.1.1 to v0.1.2

No database migration is needed for this release.

- Detected MIME types no longer include parameters such as `charset`. Change collection rules that expect `text/plain; charset=utf-8` to `text/plain`.
- `KeepOriginalFormat` takes precedence over `Format` for JPG, JPEG, PJPG, PNG, GIF, WebP and AVIF originals, preserving extension case. Other originals use `Format`, or JPEG when it is empty.
- Newly generated responsive images preserve the source image's format and extension case instead of always using JPEG. Variants of originals use `media_library_original` in their filenames, matching PHP. Existing stored paths remain readable. Regeneration writes the new names, so check the orphan scan before removing old outputs.
- Tiny placeholders now use a `32w` descriptor in `srcset`, matching PHP.
- Metadata columns accept PHP's empty JSON array `[]` as an empty map. This does not add support for PHP's media table schema.

## Upgrading from v0.1.0 to v0.1.1

- `Media` is now the native model. Replace embedded `Record` with `medialibrary.Media`, and return `&m.Media` from `NewModelStore` callbacks.
- Declare owner relationships as `Media []medialibrary.Media` with `model:"morph_many,name=owner"`. Use package functions such as `AddMedia(ctx, &article, path)`, then load through Laravel's model API.
- `Media.Owner` is the inverse polymorphic relationship. Use `OwnerType`, `OwnerID` or `Identity()` for the low-level identity. Register your owner types in `laravel.Options.Morphs` before loading the inverse.
- Metadata maps use `JSONMap[V]`, which supports ordinary indexing and native JSON database columns. Most map literals and assignments remain unchanged.
- Back up your database, deploy the new code and run `laravel migrate` before serving requests or restarting workers. The new forward migration copies existing JSON metadata into native columns and drops the old `data` column. IDs, ownership, order, revisions and timestamps are retained. Stop old workers during the upgrade because they still expect `data`.
- For custom tables, retain existing migrations and add a new migration calling `UpgradeTable(ctx, "custom_media")`. New custom tables use `CreateTable`.
- `ImageHTML` uses the overridable native `media-library::image` view. It keeps the attribute allowlist and escapes attribute values. Custom URL strategies must return safe application URLs.

## Coming from PHP

Existing PHP media tables are not read automatically. Plan a separate data and storage migration. The usage chapters explain the Go APIs and any differences from PHP where they apply.
