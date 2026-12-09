![Laravel Go Benefit](banners/laravel-go-benefit.png)

# Laravel Go Benefit

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-benefit?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-benefit/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-benefit/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-benefit/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-benefit?style=flat-square)](LICENSE.md)

Translatable benefits for [Laravel for Go](https://go.laravel.com): one `benefits` table with a translatable name and description, a unique slug and a locale fallback.

Go port of [jeffersongoncalves/laravel-benefit](https://github.com/jeffersongoncalves/laravel-benefit).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## How it differs from the PHP package

- spatie/laravel-translatable is replaced by `benefit.Translations`, a `map[string]string` stored as the same JSON locale map (`{"en":"..","pt_BR":".."}`), so a database shared with the PHP app reads the same.
- The table name is fixed (`benefits`): the PHP `benefit.table_names` config is not ported.
- The slug route key is `benefit.BySlug(ctx, slug)`. Failures come back as `error`.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-benefit
```

```go
import "github.com/jeffersongoncalves/laravel-go-benefit"

laravel.Options{
	Packages: []laravel.Package{benefit.New()},
}
```

Registering adds the migration and reads the locales.

| Env | Default | What it does |
|---|---|---|
| `APP_AVAILABLE_LOCALES` | | Comma list of the translatable locales, e.g. `en,pt_BR` |
| `APP_LOCALE` | `en` | The only locale when `APP_AVAILABLE_LOCALES` is empty |
| `APP_FALLBACK_LOCALE` | `en` | Tried when a locale has no text |

Override them in code with `benefit.New(func(l *benefit.Locales) { l.Fallback = "pt_BR" })`.

## Usage

```go
b := benefit.Benefit{
	Name:        benefit.Translations{"en": "Free Shipping", "pt_BR": "Frete Grátis"},
	Description: benefit.Translations{"en": "No shipping costs."},
	Slug:        "free-shipping",
}
err := model.Create(ctx, &b)

found, err := benefit.BySlug(ctx, "free-shipping") // nil when missing
// "pt_BR" missing → APP_FALLBACK_LOCALE → any non-empty text
text := found.Description.Translate(ctx, "pt_BR")

locales := benefit.From(ctx).Locales().Available // for your admin form
```

`Translations` has `Get(locale)` (exact, no fallback), `Set(locale, text)`, `Locales()`, `Translate(ctx, locale)` and `TranslateWith(locale, fallback)` (no app needed).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
