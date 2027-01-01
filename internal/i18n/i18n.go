package i18n

import "golang.org/x/text/language"

// Locale contains translated UI and email messages.
type Locale struct {
	Tag                language.Tag
	Motto              string
	Intro              string
	OpenSource         string
	GitHub             string
	Welcome            string
	Login              string
	Signup             string
	Email              string
	Password           string
	CurrentPassword    string
	NewPassword        string
	ConfirmPassword    string
	DisplayName        string
	Language           string
	Theme              string
	System             string
	Light              string
	Dark               string
	BrowserLanguage    string
	Apply              string
	Save               string
	Continue           string
	SignupIntro        string
	BirthDate          string
	BirthDateHint      string
	SignupUnavailable  string
	JavaScriptRequired string
	CheckEmail         string
	CheckEmailMessage  string
	CompleteSignup     string
	EmailConfirmed     string
	BetaAck            string
	PasswordHint       string
	AccountCreated     string
	Account            string
	Preferences        string
	PasswordChange     string
	PasswordChanged    string
	PasswordReset      string
	SignOut            string
	SignOutAll         string
	PreferencesSaved   string
	InvalidInput       string
	InvalidPassword    string
	InvalidCredentials string
	InvalidToken       string
	ClosedRegistration string
	TooManyRequests    string
	RequestExpired     string
	Unavailable        string
	VerifySubject      string
	VerifyEmail        string
	ResetSubject       string
	ResetEmail         string
}

// LanguageOption describes a supported language using its native name.
type LanguageOption struct {
	Code string
	Name string
	Flag string
}

func Languages() []LanguageOption {
	return []LanguageOption{
		{Code: "en-US", Name: "English (US)", Flag: "🇺🇸"},
		{Code: "pt-BR", Name: "Português (Brasil)", Flag: "🇧🇷"},
		{Code: "es-ES", Name: "Español (España)", Flag: "🇪🇸"},
	}
}

// ValidPreference accepts only supported locale codes or the empty automatic preference.
func ValidPreference(value string) bool {
	if value == "" {
		return true
	}
	for _, option := range Languages() {
		if value == option.Code {
			return true
		}
	}
	return false
}

type Catalog struct {
	locales []Locale
}

func NewCatalog() Catalog {
	return Catalog{locales: []Locale{englishUS(), portugueseBR(), spanishES()}}
}

// Resolve selects an explicit supported preference or negotiates the browser language.
func (c Catalog) Resolve(preference, acceptLanguage string) Locale {
	for _, locale := range c.locales {
		if preference == locale.Tag.String() {
			return locale
		}
	}
	return c.Match(acceptLanguage)
}

// Match selects the first supported language in the browser's preference order.
// Regional variants share the same translation. English is the default.
func (c Catalog) Match(acceptLanguage string) Locale {
	tags, _, err := language.ParseAcceptLanguage(acceptLanguage)
	if err == nil {
		for _, tag := range tags {
			base, _, _ := tag.Raw()
			for _, locale := range c.locales {
				supported, _, _ := locale.Tag.Raw()
				if base == supported {
					return locale
				}
			}
		}
	}
	return c.locales[0]
}
