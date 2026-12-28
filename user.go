// Package user is a ready-made User model for Laravel for Go: the users table the
// jeffersongoncalves starter kits share (status, profile columns, custom fields), a users
// provider that keeps inactive users out, and a cached user count kept fresh on create and
// delete.
package user

import (
	"context"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// CountCacheKey is the cache key of CachedCount; forgotten whenever a user is created or deleted.
const CountCacheKey = "users_count"

// User is the users table row. The auth package reads ID, Password, RememberToken, Email and
// EmailVerifiedAt by name.
type User struct {
	ID int64 `json:"id"`
	// Inactive users (false) can't log in through ActiveUsers.
	Status          bool                     `json:"status"`
	Name            string                   `json:"name"`
	Email           string                   `json:"email"`
	EmailVerifiedAt *time.Time               `json:"email_verified_at"`
	Password        string                   `json:"-"`
	RememberToken   *string                  `json:"-"`
	AvatarURL       *string                  `json:"avatar_url"`
	CustomFields    *db.JSON[map[string]any] `json:"custom_fields"`
	Locale          *string                  `json:"locale"`
	ThemeColor      *string                  `json:"theme_color"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}

func (User) TableName() string { return "users" }

// Register creates an active user, hashing password.
func Register(ctx context.Context, name, email, password string) (*User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	user := User{Status: true, Name: name, Email: email, Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail returns the user with email, or nil.
func FindByEmail(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("email", email).First(ctx)
	return auth.Found(&user, err)
}

// Active is the query of active users: add conditions before Get.
func Active() *model.Builder[User] { return model.Query[User]().WhereEq("status", true) }

// IsActive reports whether the user may log in.
func (u *User) IsActive() bool { return u.Status }

// HasVerifiedEmail reports whether the email is verified.
func (u User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }

// EmailForVerification makes User an auth.MustVerifyEmail, with HasVerifiedEmail.
func (u User) EmailForVerification() string { return u.Email }

// AuthIdentifier, AuthPassword and AuthRememberToken make User an auth.Authenticatable (value
// receivers: pointers don't satisfy it). AuthIdentifier keeps fmt.Sprint(ID), so existing
// sessions and remember cookies still match.
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

// MarkEmailAsVerified stores the verification time.
func (u *User) MarkEmailAsVerified(ctx context.Context) error {
	return model.Update(ctx, u, db.Values{"email_verified_at": time.Now()})
}

// Activate lets the user log in again.
func (u *User) Activate(ctx context.Context) error {
	return model.Update(ctx, u, db.Values{"status": true})
}

// Deactivate keeps the user out: ActiveUsers stops finding them, which also logs out their
// sessions on the next request.
func (u *User) Deactivate(ctx context.Context) error {
	return model.Update(ctx, u, db.Values{"status": false})
}

// ChangePassword hashes and stores a new password.
func (u *User) ChangePassword(ctx context.Context, password string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	return model.Update(ctx, u, db.Values{"password": hashed})
}

// CachedCount is the number of users, cached for a day under CountCacheKey (for dashboards).
func CachedCount(ctx context.Context) (int, error) {
	return cache.Remember(ctx, CountCacheKey, 24*time.Hour, func(ctx context.Context) (int, error) {
		return model.Query[User]().Count(ctx)
	})
}

// ActiveUsers finds only active users. Register it in the app:
//
//	Users: []laravel.UserProvider{laravel.Users[user.User](user.ActiveUsers{})},
//
// Deactivating a user logs them out on their next request.
type ActiveUsers struct {
	auth.ModelUsers[User]
}

// Find returns the active user with id, or nil.
func (ActiveUsers) Find(ctx context.Context, id string) (*User, error) {
	user, err := Active().Find(ctx, id)
	return auth.Found(&user, err)
}

// FindForLogin returns the active user with the email, or nil.
func (ActiveUsers) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := Active().WhereEq("email", email).First(ctx)
	return auth.Found(&user, err)
}

// Package registers the users migration and the count-cache listeners.
type Package struct{}

// New returns the package.
func New() *Package { return &Package{} }

// Register adds the migration and the listeners that forget CountCacheKey.
func (*Package) Register(app *laravel.Registrar) error {
	app.Migrations(Migrations...)
	app.Listeners(
		laravel.Listen(func(ctx context.Context, _ model.Created[User]) error { return cache.Forget(ctx, CountCacheKey) }),
		laravel.Listen(func(ctx context.Context, _ model.Deleted[User]) error { return cache.Forget(ctx, CountCacheKey) }),
	)
	return nil
}

// Migrations creates users; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_04_400000_create_users_table", Run: createTable}}

func createTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(t *schema.Blueprint) {
		t.ID()
		t.Boolean("status").Default(true)
		t.String("name")
		t.String("email").Unique()
		t.Timestamp("email_verified_at").Nullable()
		t.String("password")
		t.RememberToken()
		t.String("avatar_url").Nullable()
		t.JSON("custom_fields").Nullable()
		t.String("locale").Nullable()
		t.String("theme_color").Nullable()
		t.Timestamps()
	})
}
