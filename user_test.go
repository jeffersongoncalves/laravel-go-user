package user_test

import (
	"fmt"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/jeffersongoncalves/laravel-go-user"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{user.New()},
		Users:    []laravel.UserProvider{laravel.Users[user.User](user.ActiveUsers{})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[user.User]{})
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/me", func(r *web.Request) *web.Response {
				if u := auth.User[user.User](r); u != nil {
					return web.Text(u.Name)
				}
				return web.Text("guest")
			})
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestUsersRegisterAndGetLockedOut(t *testing.T) {
	ctx := newApp(t).Context()
	ada := must(user.Register(ctx, "Ada", "ada@acme.com", "secret-pass"))
	if !ada.IsActive() || ada.HasVerifiedEmail() || !hash.Check("secret-pass", ada.Password) {
		t.Fatalf("registered = %+v", ada)
	}

	users := user.ActiveUsers{}
	if must(users.FindForLogin(ctx, "ada@acme.com")) == nil {
		t.Fatal("active user not found")
	}
	if err := users.UpdateRememberToken(ctx, ada, "token-1"); err != nil {
		t.Fatal(err)
	}
	if found := must(users.Find(ctx, fmt.Sprint(ada.ID))); found.RememberToken == nil || *found.RememberToken != "token-1" {
		t.Errorf("remember token = %v", found.RememberToken)
	}

	if err := ada.Deactivate(ctx); err != nil {
		t.Fatal(err)
	}
	if must(users.FindForLogin(ctx, "ada@acme.com")) != nil || must(users.Find(ctx, fmt.Sprint(ada.ID))) != nil {
		t.Error("inactive user still found")
	}
	if err := ada.Activate(ctx); err != nil {
		t.Fatal(err)
	}

	if err := users.MarkEmailAsVerified(ctx, ada); err != nil {
		t.Fatal(err)
	}
	if !must(user.FindByEmail(ctx, "ada@acme.com")).HasVerifiedEmail() {
		t.Error("email not verified")
	}
	if err := ada.ChangePassword(ctx, "new-pass-123"); err != nil || !hash.Check("new-pass-123", ada.Password) {
		t.Errorf("ChangePassword: %v", err)
	}
}

func TestTheCachedCountRefreshesOnCreateAndDelete(t *testing.T) {
	ctx := newApp(t).Context()
	must(user.Register(ctx, "Ada", "ada@acme.com", "secret-pass"))
	if n := must(user.CachedCount(ctx)); n != 1 {
		t.Errorf("count = %d", n)
	}
	if !must(cache.Has(ctx, user.CountCacheKey)) {
		t.Error("count not cached")
	}
	bob := must(user.Register(ctx, "Bob", "bob@acme.com", "secret-pass"))
	if n := must(user.CachedCount(ctx)); n != 2 {
		t.Errorf("count after create = %d", n)
	}
	if err := model.Delete(ctx, bob); err != nil {
		t.Fatal(err)
	}
	if n := must(user.CachedCount(ctx)); n != 1 {
		t.Errorf("count after delete = %d", n)
	}
	if n := must(user.Active().Count(ctx)); n != 1 {
		t.Errorf("active = %d", n)
	}
}

func TestTheSessionServesTheUser(t *testing.T) {
	client := newApp(t)
	ada := must(user.Register(client.Context(), "Ada", "ada@acme.com", "secret-pass"))
	client.Get("/me").AssertOK().AssertSee("guest")
	client.ActingAs(ada).Get("/me").AssertOK().AssertSee("Ada")
}
