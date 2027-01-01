package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCatalogCompleteness(t *testing.T) {
	catalog := NewCatalog()
	options := Languages()
	if len(options) != len(catalog.locales) {
		t.Fatal("language options and translation catalogs differ")
	}
	seen := make(map[string]bool)
	for _, option := range options {
		t.Run(option.Code, func(t *testing.T) {
			locale := catalog.Resolve(option.Code, "")
			if locale.Tag.String() != option.Code || !ValidPreference(option.Code) || seen[option.Code] || strings.TrimSpace(option.Name) == "" || strings.TrimSpace(option.Flag) == "" {
				t.Fatalf("invalid or duplicate language option: %+v", option)
			}
			seen[option.Code] = true
			fields := reflect.ValueOf(locale)
			for i := range fields.NumField() {
				field := fields.Field(i)
				if field.Kind() == reflect.String && strings.TrimSpace(field.String()) == "" {
					t.Errorf("missing translation for %s", fields.Type().Field(i).Name)
				}
			}
		})
	}
}

func TestLocaleResolution(t *testing.T) {
	catalog := NewCatalog()
	for _, tc := range []struct {
		name, preference, header, want string
	}{
		{"no preference", "", "", "en-US"},
		{"explicit preference", "es-ES", "pt-BR", "es-ES"},
		{"browser preference", "", "pt-BR", "pt-BR"},
		{"invalid explicit preference", "pt-PT", "es-ES", "es-ES"},
		{"Portuguese variant", "", "pt-PT", "pt-BR"},
		{"Spanish variant", "", "es-MX", "es-ES"},
		{"English variant", "", "en-GB", "en-US"},
		{"generic language", "", "pt", "pt-BR"},
		{"weighted preferences", "", "pt-PT;q=0.9, es-ES;q=0.8", "pt-BR"},
		{"later supported language", "", "ja-JP, es;q=0.7", "es-ES"},
		{"zero weight", "", "es-ES;q=0, pt;q=0.5", "pt-BR"},
		{"same weight", "", "es-MX, pt-BR", "es-ES"},
		{"unsupported language", "", "ca, ja-JP", "en-US"},
		{"wildcard", "", "*", "en-US"},
		{"malformed header", "", "not a language", "en-US"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := catalog.Resolve(tc.preference, tc.header).Tag.String(); got != tc.want {
				t.Errorf("resolved locale = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestValidPreference(t *testing.T) {
	for _, value := range []string{"", "en-US", "es-ES", "pt-BR"} {
		if !ValidPreference(value) {
			t.Errorf("rejected valid preference %q", value)
		}
	}
	for _, value := range []string{"pt-PT", "es", "en-us", "system", "en-US,es-ES", " es-ES", "*"} {
		if ValidPreference(value) {
			t.Errorf("accepted invalid preference %q", value)
		}
	}
}
