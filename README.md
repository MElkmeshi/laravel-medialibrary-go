# Associate files and image conversions with Laravel Go models

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-medialibrary-go?style=flat-square)](https://github.com/spatie/laravel-medialibrary-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-medialibrary-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-medialibrary-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-medialibrary-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-medialibrary-go)

This package associates files with Laravel Go models. Store originals on any configured disk, organize them in collections, and generate thumbnails and responsive images. Collection profiles, media models, jobs and storage strategies are replaceable.

This is the Go port of [spatie/laravel-medialibrary](https://github.com/spatie/laravel-medialibrary). It uses Laravel Go's native package registrar and explicit owner identities instead of PHP traits. Media Library Pro components are not included.

This port is under development and has no release yet. The default image processor awaits Image Go's first release. Image Optimizer Go v0.1.0 is available for the remaining integration. Current conversions require an explicit `Config.Processor`. The installation command and default-processor documentation below describe the intended first release, not a version available today.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-medialibrary-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-medialibrary-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 and `go.laravel.com v0.1.0`:

```sh
go get github.com/spatie/laravel-medialibrary-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-medialibrary-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ medialibrary.New() },
    }
}
```

Run your application's `laravel migrate` command to create the media table. Conversions require ImageMagick 7. See [requirements](docs/requirements.md) for PDF, SVG, video and optimization dependencies.

## Usage

```go
library := medialibrary.From(r)
owner := medialibrary.Owner{Type: "article", ID: "42"}

media, err := library.AddMedia(owner, "/path/to/photo.jpg").
    PreservingOriginal().
    ToMediaCollection(r, "images")
if err != nil {
    return web.Fail(err)
}

url, err := library.URL(r, media, "")
if err != nil {
    return web.Fail(err)
}
return web.JSON(map[string]string{"url": url})
```

`r` is the handler's `*web.Request`. Jobs and commands pass their `context.Context`. The owner must already be saved. Authorize access to the owner and media in your application.

Register conversions and collections at startup:

```go
medialibrary.New(func(cfg *medialibrary.Config) {
    cfg.Profiles["article"] = medialibrary.StaticProfile{
        MediaCollections: []medialibrary.Collection{
            {Name: "images", AcceptsMIMETypes: []string{"image/jpeg", "image/png"}},
        },
        MediaConversions: []medialibrary.Conversion{
            {Name: "thumb", Width: 368, Height: 232, Fit: "crop"},
        },
    }
})
```

Conversions are queued by default. Configure Laravel's queue and run a worker, or set `cfg.QueueConversions = false` for synchronous processing. Workers resolve current profiles and media metadata when they execute.

Read the [documentation in this repository](docs/introduction.md). The documentation follows the PHP package's chapters with Go examples.

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-medialibrary-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
