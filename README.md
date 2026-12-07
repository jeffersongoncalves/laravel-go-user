![Laravel Go User](banners/laravel-go-user.png)

# Laravel Go User

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-user?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-user/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-user/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-user/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-user?style=flat-square)](LICENSE.md)

A ready-made `User` model for [Laravel for Go](https://go.laravel.com): the `users` table the jeffersongoncalves starter kits share (status, profile columns, custom fields), a users provider that keeps inactive users out, and a cached user count kept fresh on create and delete.

Go port of [jeffersongoncalves/laravel-user](https://github.com/jeffersongoncalves/laravel-user).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-user
```

```go
import (
	"go.laravel.com/auth"

	"github.com/jeffersongoncalves/laravel-go-user"
)

laravel.Options{
	Packages: []laravel.Package{user.New()}, // users migration + count-cache listeners
	Users:    []laravel.UserProvider{laravel.Users[user.User](user.ActiveUsers{})},
	Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(auth.Session[user.User]{})
	},
}
```

The `users` table has `status` (default true), `name`, `email` (unique), `email_verified_at`, `password`, `remember_token`, `avatar_url`, `custom_fields` (JSON), `locale`, `theme_color` and timestamps. If your app already creates `users`, drop its migration or skip this package.

## Usage

```go
ada, err := user.Register(ctx, "Ada", "ada@acme.com", "secret-pass") // active, password hashed
user.FindByEmail(ctx, "ada@acme.com")  // nil when missing
user.Active()                           // query of active users

ada.Deactivate(ctx)                     // ActiveUsers stops finding her: logged out on the next request
ada.Activate(ctx)
ada.MarkEmailAsVerified(ctx)
ada.ChangePassword(ctx, "new-pass-123")

user.CachedCount(ctx)                   // cached for a day under "users_count"
```

`CachedCount` is forgotten on `model.Created[user.User]` and `model.Deleted[user.User]`, so it stays fresh when users are created with `model.Create` or deleted with `model.Delete` (a bulk query delete fires no event).

## Errors

Every database call returns an `error`; lookups return `nil` (not an error) when nothing matches. Differences from the PHP package: the provider is `ActiveUsers` on the app's `Users` option instead of a guard config. For a separate admin login see [laravel-go-admin](https://github.com/jeffersongoncalves/laravel-go-admin).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
