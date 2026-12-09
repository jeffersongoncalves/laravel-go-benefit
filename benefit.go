// Package benefit stores translatable benefits for Laravel for Go (table benefits). The name
// and description are JSON locale maps (Translations), the same storage as the PHP package
// with spatie/laravel-translatable.
package benefit

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Benefit is a translatable benefit. PHP routes it by Slug: see BySlug.
type Benefit struct {
	ID          int64        `json:"id"`
	Name        Translations `json:"name"`
	Description Translations `json:"description"`
	Slug        string       `json:"slug"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

func (Benefit) TableName() string { return "benefits" }

// BySlug returns the benefit with slug (the PHP route key), nil when none.
func BySlug(ctx context.Context, slug string) (*Benefit, error) {
	b, err := model.Query[Benefit]().WhereEq("slug", slug).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &b, err
}

// Package registers the migration and the locales.
type Package struct {
	configure []func(*Locales)
	locales   Locales
}

// New returns the package; configure runs after the env is read.
func New(configure ...func(*Locales)) *Package { return &Package{configure: configure} }

// Register reads the locales from the env and adds the migration.
func (p *Package) Register(app *laravel.Registrar) error {
	locales := LocalesFromEnv(app.Env())
	for _, c := range p.configure {
		c(&locales)
	}
	p.locales = locales
	app.Services(p)
	app.Migrations(Migrations...)
	return nil
}

// Locales returns the configured locales.
func (p *Package) Locales() Locales { return p.locales }

// From returns the registered package.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Migrations creates benefits; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_09_100000_create_benefits_table", Run: createTable}}

func createTable(ctx context.Context) error {
	return schema.Create(ctx, "benefits", func(t *schema.Blueprint) {
		t.ID()
		t.JSON("name")
		t.JSON("description")
		t.String("slug").Unique()
		t.Timestamps()
	})
}
