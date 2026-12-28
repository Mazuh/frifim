package i18n

import "golang.org/x/text/language"

// Locale contains the translated UI messages for a supported language.
type Locale struct {
	Tag        language.Tag
	HelloWorld string
}

// Catalog matches requested languages to the supported translations.
type Catalog struct {
	matcher language.Matcher
	locales []Locale
}

func NewCatalog() Catalog {
	locales := []Locale{
		{Tag: language.AmericanEnglish, HelloWorld: "Hello World"},
		{Tag: language.BrazilianPortuguese, HelloWorld: "Olá, mundo"},
		{Tag: language.EuropeanSpanish, HelloWorld: "Hola, mundo"},
	}
	tags := make([]language.Tag, 0, len(locales))
	for _, locale := range locales {
		tags = append(tags, locale.Tag)
	}
	return Catalog{matcher: language.NewMatcher(tags), locales: locales}
}

// Match selects a supported locale from Accept-Language, defaulting to English.
func (c Catalog) Match(acceptLanguage string) Locale {
	_, index := language.MatchStrings(c.matcher, acceptLanguage)
	return c.locales[index]
}
