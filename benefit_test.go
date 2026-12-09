package benefit_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/jeffersongoncalves/laravel-go-benefit"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{benefit.New()},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL":          "sqlite::memory:",
		"APP_AVAILABLE_LOCALES": "en,pt_BR",
	}), laraveltest.RefreshDatabase)
}

func create(t *testing.T, client *laraveltest.Client, slug string, name benefit.Translations) benefit.Benefit {
	t.Helper()
	b := benefit.Benefit{Name: name, Description: benefit.Translations{"en": "No shipping costs."}, Slug: slug}
	if err := model.Create(client.Context(), &b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTranslationsFallBackToTheFallbackLocaleThenAnyValue(t *testing.T) {
	tr := benefit.Translations{"en": "Free Shipping", "pt_BR": "Frete Grátis"}
	if tr.TranslateWith("pt_BR", "en") != "Frete Grátis" || tr.TranslateWith("es", "en") != "Free Shipping" {
		t.Error("requested, then fallback")
	}
	if (benefit.Translations{"pt_BR": "Frete Grátis", "en": ""}).TranslateWith("es", "en") != "Frete Grátis" {
		t.Error("any non-empty value")
	}
	if (benefit.Translations{}).TranslateWith("en", "en") != "" {
		t.Error("empty")
	}
}

func TestTranslationsStoreThePHPJSONShape(t *testing.T) {
	tr := benefit.Translations{}
	tr.Set("pt_BR", "Olá").Set("en", "Hi")
	if v, _ := tr.Value(); v != `{"en":"Hi","pt_BR":"Olá"}` {
		t.Errorf("value = %v", v)
	}
	if !slices.Equal(tr.Locales(), []string{"en", "pt_BR"}) {
		t.Errorf("locales = %v", tr.Locales())
	}
}

func TestLocalesFromEnv(t *testing.T) {
	l := benefit.LocalesFromEnv(config.NewEnv(map[string]string{"APP_AVAILABLE_LOCALES": "en, pt_BR"}))
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
	l = benefit.LocalesFromEnv(config.NewEnv(map[string]string{"APP_LOCALE": "pt_BR", "APP_FALLBACK_LOCALE": "pt_BR"}))
	if !slices.Equal(l.Available, []string{"pt_BR"}) || l.Fallback != "pt_BR" {
		t.Errorf("locales = %+v", l)
	}
}

func TestRegistersTheLocales(t *testing.T) {
	l := benefit.From(newApp(t).Context()).Locales()
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
}

func TestStoresAndRetrievesTranslationsPerLocale(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	created := benefit.Benefit{
		Name:        benefit.Translations{"en": "Free Shipping", "pt_BR": "Frete Grátis"},
		Description: benefit.Translations{"en": "No shipping costs.", "pt_BR": "Sem custo de frete."},
		Slug:        "free-shipping",
	}
	if err := model.Create(ctx, &created); err != nil {
		t.Fatal(err)
	}
	b, err := model.Find[benefit.Benefit](ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b.Name.Get("en") != "Free Shipping" || b.Name.Get("pt_BR") != "Frete Grátis" {
		t.Errorf("name = %v", b.Name)
	}
	if b.Description.Translate(ctx, "pt_BR") != "Sem custo de frete." {
		t.Errorf("description = %v", b.Description)
	}
}

func TestFallsBackToTheFallbackLocale(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	b := create(t, client, "free-shipping", benefit.Translations{"en": "Free Shipping"})
	b, _ = model.Find[benefit.Benefit](ctx, b.ID)
	if b.Name.Get("es") != "" || b.Name.Translate(ctx, "es") != "Free Shipping" {
		t.Errorf("name = %v", b.Name)
	}
}

func TestFindsByAUniqueSlug(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	b := create(t, client, "free-shipping", benefit.Translations{"en": "A"})
	if got, err := benefit.BySlug(ctx, "free-shipping"); err != nil || got == nil || got.ID != b.ID {
		t.Errorf("by slug = %v, %v", got, err)
	}
	if got, err := benefit.BySlug(ctx, "nope"); err != nil || got != nil {
		t.Errorf("missing = %v, %v", got, err)
	}
	dup := benefit.Benefit{Name: benefit.Translations{"en": "B"}, Description: benefit.Translations{}, Slug: "free-shipping"}
	if err := model.Create(ctx, &dup); !db.IsUniqueViolation(err) {
		t.Errorf("duplicate slug: %v", err)
	}
}
