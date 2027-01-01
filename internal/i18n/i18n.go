package i18n

import "golang.org/x/text/language"

// Locale contains translated UI and email messages.
type Locale struct {
	Tag                language.Tag
	HelloWorld         string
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
	English            string
	Portuguese         string
	Spanish            string
	Apply              string
	Save               string
	Continue           string
	SignupIntro        string
	BirthDate          string
	BirthDateHint      string
	BirthDateError     string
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

type Catalog struct {
	matcher language.Matcher
	locales []Locale
}

func NewCatalog() Catalog {
	locales := []Locale{
		{Tag: language.AmericanEnglish,
			HelloWorld:         "Hello World",
			Motto:              "Home life, sorted.",
			Intro:              "Organize your household finances and shopping lists.",
			OpenSource:         "Open source, self-hosted.",
			GitHub:             "View on GitHub",
			Welcome:            "Welcome back",
			Login:              "Sign in",
			Signup:             "Create account",
			Email:              "Email",
			Password:           "Password",
			CurrentPassword:    "Current password",
			NewPassword:        "New password",
			ConfirmPassword:    "Confirm password",
			DisplayName:        "Display name",
			Language:           "Language",
			Theme:              "Appearance",
			System:             "System",
			Light:              "Light",
			Dark:               "Dark",
			English:            "English (US)",
			Portuguese:         "Portuguese (Brazil)",
			Spanish:            "Spanish (Spain)",
			Apply:              "Apply",
			Save:               "Save changes",
			Continue:           "Continue",
			SignupIntro:        "Enter your email to receive a registration link.",
			BirthDate:          "Date of birth",
			BirthDateHint:      "Used only to check your age, without saving the date.",
			BirthDateError:     "Registration is unavailable for your age group or the date is invalid.",
			JavaScriptRequired: "Enable JavaScript to complete the age check.",
			CheckEmail:         "Check your email",
			CheckEmailMessage:  "If the address can be registered, a link will arrive shortly. You can request another link if needed.",
			CompleteSignup:     "Finish creating your account",
			EmailConfirmed:     "Choose your name and password to finish registration.",
			BetaAck:            "I understand that Frifim is in beta.",
			PasswordHint:       "Use at least 15 characters and avoid common passwords.",
			AccountCreated:     "Account created. You can now sign in.",
			Account:            "Your account",
			Preferences:        "Profile and preferences",
			PasswordChange:     "Change password",
			PasswordChanged:    "Password updated. Sign in again.",
			PasswordReset:      "Reset password",
			SignOut:            "Sign out",
			SignOutAll:         "Sign out on all devices",
			PreferencesSaved:   "Preferences saved.",
			InvalidInput:       "Check the information you entered.",
			InvalidPassword:    "Choose a longer, less common password, and make sure both entries match.",
			InvalidCredentials: "The email or password is incorrect.",
			InvalidToken:       "This link is invalid, expired or already used.",
			ClosedRegistration: "Registration is currently closed.",
			TooManyRequests:    "Too many attempts. Please try again later.",
			RequestExpired:     "This form has expired. Reload the page and try again.",
			Unavailable:        "Something went wrong. Please try again later.",
			VerifySubject:      "Finish creating your Frifim account",
			VerifyEmail:        "Open this link to choose your password and finish creating your account. The link expires in 24 hours. If you already have an account or did not request this link, you can ignore this message.",
			ResetSubject:       "Reset your Frifim password",
			ResetEmail:         "Open this link to choose a new password. The link expires in one hour. If you did not request it, contact your administrator.",
		},
		{Tag: language.BrazilianPortuguese,
			HelloWorld:         "Olá, mundo",
			Motto:              "A vida em casa, em ordem.",
			Intro:              "Organize as finanças e listas de compras da sua casa.",
			OpenSource:         "Código aberto, hospedagem própria.",
			GitHub:             "Ver no GitHub",
			Welcome:            "Bem-vindo de volta",
			Login:              "Entrar",
			Signup:             "Criar conta",
			Email:              "E-mail",
			Password:           "Senha",
			CurrentPassword:    "Senha atual",
			NewPassword:        "Nova senha",
			ConfirmPassword:    "Confirmar senha",
			DisplayName:        "Nome de exibição",
			Language:           "Idioma",
			Theme:              "Aparência",
			System:             "Sistema",
			Light:              "Claro",
			Dark:               "Escuro",
			English:            "Inglês (EUA)",
			Portuguese:         "Português (Brasil)",
			Spanish:            "Espanhol (Espanha)",
			Apply:              "Aplicar",
			Save:               "Salvar alterações",
			Continue:           "Continuar",
			SignupIntro:        "Informe seu e-mail para receber um link de cadastro.",
			BirthDate:          "Data de nascimento",
			BirthDateHint:      "Usada apenas para verificar a idade, sem salvar a data.",
			BirthDateError:     "O cadastro não está disponível para sua faixa etária ou a data é inválida.",
			JavaScriptRequired: "Ative o JavaScript para concluir a verificação de idade.",
			CheckEmail:         "Confira seu e-mail",
			CheckEmailMessage:  "Se o endereço puder ser cadastrado, um link chegará em breve. Você pode solicitar outro link se necessário.",
			CompleteSignup:     "Conclua a criação da conta",
			EmailConfirmed:     "Escolha seu nome e senha para concluir o cadastro.",
			BetaAck:            "Entendo que o Frifim está em beta.",
			PasswordHint:       "Use pelo menos 15 caracteres e evite senhas comuns.",
			AccountCreated:     "Conta criada. Você já pode entrar.",
			Account:            "Sua conta",
			Preferences:        "Perfil e preferências",
			PasswordChange:     "Alterar senha",
			PasswordChanged:    "Senha atualizada. Entre novamente.",
			PasswordReset:      "Redefinir senha",
			SignOut:            "Sair",
			SignOutAll:         "Sair de todos os dispositivos",
			PreferencesSaved:   "Preferências salvas.",
			InvalidInput:       "Confira as informações inseridas.",
			InvalidPassword:    "Escolha uma senha mais longa e menos comum, e confira se as duas senhas coincidem.",
			InvalidCredentials: "O e-mail ou a senha está incorreto.",
			InvalidToken:       "Este link é inválido, expirou ou já foi usado.",
			ClosedRegistration: "O cadastro está fechado no momento.",
			TooManyRequests:    "Muitas tentativas. Tente novamente mais tarde.",
			RequestExpired:     "Este formulário expirou. Recarregue a página e tente novamente.",
			Unavailable:        "Ocorreu um erro. Tente novamente mais tarde.",
			VerifySubject:      "Conclua a criação da sua conta Frifim",
			VerifyEmail:        "Abra este link para escolher sua senha e concluir o cadastro. O link expira em 24 horas. Se você já tem uma conta ou não solicitou este link, ignore esta mensagem.",
			ResetSubject:       "Redefina sua senha do Frifim",
			ResetEmail:         "Abra este link para escolher uma nova senha. O link expira em uma hora. Se você não o solicitou, fale com o administrador.",
		},
		{Tag: language.EuropeanSpanish,
			HelloWorld:         "Hola, mundo",
			Motto:              "La vida en casa, en orden.",
			Intro:              "Organiza las finanzas y las listas de la compra de tu hogar.",
			OpenSource:         "Código abierto, alojamiento propio.",
			GitHub:             "Ver en GitHub",
			Welcome:            "Te damos la bienvenida de nuevo",
			Login:              "Iniciar sesión",
			Signup:             "Crear cuenta",
			Email:              "Correo electrónico",
			Password:           "Contraseña",
			CurrentPassword:    "Contraseña actual",
			NewPassword:        "Nueva contraseña",
			ConfirmPassword:    "Confirmar contraseña",
			DisplayName:        "Nombre visible",
			Language:           "Idioma",
			Theme:              "Apariencia",
			System:             "Sistema",
			Light:              "Claro",
			Dark:               "Oscuro",
			English:            "Inglés (EE. UU.)",
			Portuguese:         "Portugués (Brasil)",
			Spanish:            "Español (España)",
			Apply:              "Aplicar",
			Save:               "Guardar cambios",
			Continue:           "Continuar",
			SignupIntro:        "Introduce tu correo para recibir un enlace de registro.",
			BirthDate:          "Fecha de nacimiento",
			BirthDateHint:      "Se utiliza solo para comprobar tu edad, sin guardar la fecha.",
			BirthDateError:     "El registro no está disponible para tu grupo de edad o la fecha no es válida.",
			JavaScriptRequired: "Activa JavaScript para completar la comprobación de edad.",
			CheckEmail:         "Consulta tu correo",
			CheckEmailMessage:  "Si la dirección puede registrarse, recibirás un enlace en breve. Puedes solicitar otro si es necesario.",
			CompleteSignup:     "Termina de crear tu cuenta",
			EmailConfirmed:     "Elige tu nombre y contraseña para completar el registro.",
			BetaAck:            "Entiendo que Frifim está en fase beta.",
			PasswordHint:       "Usa al menos 15 caracteres y evita contraseñas comunes.",
			AccountCreated:     "Cuenta creada. Ya puedes iniciar sesión.",
			Account:            "Tu cuenta",
			Preferences:        "Perfil y preferencias",
			PasswordChange:     "Cambiar contraseña",
			PasswordChanged:    "Contraseña actualizada. Inicia sesión de nuevo.",
			PasswordReset:      "Restablecer contraseña",
			SignOut:            "Cerrar sesión",
			SignOutAll:         "Cerrar sesión en todos los dispositivos",
			PreferencesSaved:   "Preferencias guardadas.",
			InvalidInput:       "Comprueba los datos introducidos.",
			InvalidPassword:    "Elige una contraseña más larga y menos común, y comprueba que las dos coinciden.",
			InvalidCredentials: "El correo o la contraseña no es correcto.",
			InvalidToken:       "Este enlace no es válido, ha caducado o ya se ha utilizado.",
			ClosedRegistration: "El registro está cerrado en este momento.",
			TooManyRequests:    "Demasiados intentos. Inténtalo más tarde.",
			RequestExpired:     "Este formulario ha caducado. Recarga la página e inténtalo de nuevo.",
			Unavailable:        "Se ha producido un error. Inténtalo más tarde.",
			VerifySubject:      "Termina de crear tu cuenta de Frifim",
			VerifyEmail:        "Abre este enlace para elegir tu contraseña y completar el registro. Caduca en 24 horas. Si ya tienes una cuenta o no has solicitado este enlace, puedes ignorar este mensaje.",
			ResetSubject:       "Restablece tu contraseña de Frifim",
			ResetEmail:         "Abre este enlace para elegir una contraseña nueva. Caduca en una hora. Si no lo has solicitado, contacta con tu administrador.",
		},
	}
	tags := make([]language.Tag, 0, len(locales))
	for _, locale := range locales {
		tags = append(tags, locale.Tag)
	}
	return Catalog{matcher: language.NewMatcher(tags), locales: locales}
}

// Match selects a supported locale, defaulting to English.
func (c Catalog) Match(acceptLanguage string) Locale {
	_, index := language.MatchStrings(c.matcher, acceptLanguage)
	return c.locales[index]
}
