package messages

// Uzbek Latin: oʻ and gʻ are written with U+02BB, the sign ʼ is U+02BC.

type emailText struct{ Subject, Intro, Outro string }

var signupCodeTexts = map[Language]emailText{
	Uzbek: {
		Subject: "AuthBridge: tasdiqlash kodi",
		Intro:   "Roʻyxatdan oʻtishni yakunlash uchun shu kodni kiriting:",
		Outro:   "Kod 10 daqiqa amal qiladi. Uni hech kimga aytmang. Agar roʻyxatdan oʻtmagan boʻlsangiz, bu xatga eʼtibor bermang.",
	},
	Russian: {
		Subject: "AuthBridge: код подтверждения",
		Intro:   "Чтобы завершить регистрацию, введите этот код:",
		Outro:   "Код действует 10 минут. Никому его не сообщайте. Если вы не регистрировались, не обращайте внимания на это письмо.",
	},
	English: {
		Subject: "AuthBridge: confirmation code",
		Intro:   "To finish signing up, enter this code:",
		Outro:   "The code works for 10 minutes. Do not share it with anyone. If you did not sign up, ignore this email.",
	},
}

var accountExistsTexts = map[Language]emailText{
	Uzbek: {
		Subject: "AuthBridge: sizda hisob bor",
		Intro:   "Shu email bilan roʻyxatdan oʻtishga urinish boʻldi, lekin sizda allaqachon hisob bor. Kiring yoki parolni tiklang.",
		Outro:   "Agar bu siz boʻlmasangiz, bu xatga eʼtibor bermang: hisobingizda hech narsa oʻzgarmadi.",
	},
	Russian: {
		Subject: "AuthBridge: у вас уже есть аккаунт",
		Intro:   "Кто-то пытался зарегистрироваться с этим адресом, но у вас уже есть аккаунт. Войдите или восстановите пароль.",
		Outro:   "Если это были не вы, не обращайте внимания на это письмо: в вашем аккаунте ничего не изменилось.",
	},
	English: {
		Subject: "AuthBridge: you already have an account",
		Intro:   "Someone tried to sign up with this email, but you already have an account. Sign in or reset your password.",
		Outro:   "If this was not you, ignore this email: nothing has changed in your account.",
	},
}

var emailVerificationTexts = map[Language]emailText{
	Uzbek: {
		Subject: "AuthBridge: emailni tasdiqlash kodi",
		Intro:   "Emailingizni tasdiqlash uchun hisob sahifasida shu kodni kiriting:",
		Outro:   "Kod 10 daqiqa amal qiladi. Uni hech kimga aytmang. Agar buni siz soʻramagan boʻlsangiz, bu xatga eʼtibor bermang.",
	},
	Russian: {
		Subject: "AuthBridge: код для подтверждения почты",
		Intro:   "Чтобы подтвердить почту, введите этот код на странице аккаунта:",
		Outro:   "Код действует 10 минут. Никому его не сообщайте. Если вы этого не запрашивали, не обращайте внимания на это письмо.",
	},
	English: {
		Subject: "AuthBridge: code to confirm your email",
		Intro:   "To confirm your email, enter this code on the account page:",
		Outro:   "The code works for 10 minutes. Do not share it with anyone. If you did not ask for it, ignore this email.",
	},
}

var emailBelongsToAccountTexts = map[Language]emailText{
	Uzbek: {
		Subject: "AuthBridge: bu email boshqa hisobga tegishli",
		Intro:   "Shu emailni boshqa hisobga qoʻshishga urinish boʻldi, lekin u bilan ochilgan hisob allaqachon bor. Oʻsha hisobga kiring yoki uning parolini tiklang.",
		Outro:   "Agar bu siz boʻlmasangiz, bu xatga eʼtibor bermang: hisobingizda hech narsa oʻzgarmadi.",
	},
	Russian: {
		Subject: "AuthBridge: эта почта принадлежит другому аккаунту",
		Intro:   "Кто-то пытался добавить этот адрес в другой аккаунт, но аккаунт с ним уже есть. Войдите в него или восстановите его пароль.",
		Outro:   "Если это были не вы, не обращайте внимания на это письмо: в вашем аккаунте ничего не изменилось.",
	},
	English: {
		Subject: "AuthBridge: this email belongs to another account",
		Intro:   "Someone tried to add this email to another account, but an account with it already exists. Sign in to that account or reset its password.",
		Outro:   "If this was not you, ignore this email: nothing has changed in your account.",
	},
}

var passwordResetTexts = map[Language]emailText{
	Uzbek: {
		Subject: "AuthBridge: parolni tiklash",
		Intro:   "Yangi parol oʻrnatish uchun havolani oching:",
		Outro:   "Havola 30 daqiqa amal qiladi va bir marta ishlaydi. Agar buni siz soʻramagan boʻlsangiz, bu xatga eʼtibor bermang: parolingiz oʻzgarmaydi.",
	},
	Russian: {
		Subject: "AuthBridge: восстановление пароля",
		Intro:   "Чтобы задать новый пароль, откройте ссылку:",
		Outro:   "Ссылка действует 30 минут и срабатывает один раз. Если вы этого не запрашивали, не обращайте внимания на это письмо: пароль не изменится.",
	},
	English: {
		Subject: "AuthBridge: password reset",
		Intro:   "To set a new password, open the link:",
		Outro:   "The link works for 30 minutes and only once. If you did not ask for it, ignore this email: your password will not change.",
	},
}

var linkLabels = map[Language]struct{ signIn, forgotPassword, resetPassword string }{
	Uzbek:   {signIn: "Kirish", forgotPassword: "Parolni tiklash", resetPassword: "Yangi parol oʻrnatish"},
	Russian: {signIn: "Войти", forgotPassword: "Восстановить пароль", resetPassword: "Задать новый пароль"},
	English: {signIn: "Sign in", forgotPassword: "Reset password", resetPassword: "Set a new password"},
}
