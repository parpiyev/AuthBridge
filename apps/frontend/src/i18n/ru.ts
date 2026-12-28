import type { AppErrorCodeType } from '@/common/errors';

const pluralRules = new Intl.PluralRules('ru');

function pluralize(count: number, one: string, few: string, many: string): string {
  const form = pluralRules.select(count);
  if (form === 'one') return `${count} ${one}`;

  return `${count} ${form === 'few' ? few : many}`;
}

export const ru = {
  language: 'Язык',
  loading: 'Загрузка…',
  retry: 'Повторить',
  cancel: 'Отмена',
  save: 'Сохранить',
  minutes: (count: number) => pluralize(count, 'минуту', 'минуты', 'минут'),
  hours: (count: number) => pluralize(count, 'час', 'часа', 'часов'),
  seconds: (count: number) => pluralize(count, 'секунду', 'секунды', 'секунд'),

  slogan: 'Четыре пути, один аккаунт',
  sloganText: 'Google, Facebook, Telegram или email. Входите тем, что удобнее.',

  fullName: 'Имя',
  email: 'Email',
  emailPlaceholder: 'imya@primer.uz',
  password: 'Пароль',
  newPassword: 'Новый пароль',
  confirmPassword: 'Повторите пароль',
  passwordHint: 'Не меньше 8 символов. Длинная фраза надёжнее короткого сложного пароля.',
  showPassword: 'Показать пароль',
  hidePassword: 'Скрыть пароль',
  showConfirmation: 'Показать повтор пароля',
  hideConfirmation: 'Скрыть повтор пароля',

  continueWith: 'Продолжить через {provider}',
  orWithEmail: 'или по email',
  consent: 'Продолжая, вы принимаете {terms} и {privacy}.',
  consentTerms: 'условия использования',
  consentPrivacy: 'политику конфиденциальности',

  loginTitle: 'Войдите в аккаунт',
  reauthenticationTitle: 'Войдите ещё раз',
  reauthenticationText: 'Для этого действия нужен недавний вход. Войдите снова, чтобы продолжить.',
  reauthenticationWhich: 'Ваш аккаунт: {account}',
  signInWithAnother: 'Войти в другой аккаунт',
  signIn: 'Войти',
  forgotPassword: 'Забыли пароль?',
  noAccount: 'Нет аккаунта?',
  toRegister: 'Зарегистрируйтесь',
  backToAccount: 'Вернуться в аккаунт',

  registerTitle: 'Создайте аккаунт',
  signUp: 'Зарегистрироваться',
  hasAccount: 'Уже есть аккаунт?',
  toLogin: 'Войдите',

  codeTitle: 'Подтвердите email',
  codeText: 'Мы отправили код из 6 цифр на {email}. Код действует 10 минут.',
  code: 'Код',
  confirm: 'Подтвердить',
  resendWait: 'Код не пришёл? Новый можно запросить через {time}. Проверьте и папку «Спам».',
  resendHint: 'Код не пришёл? Проверьте папку «Спам» или запросите новый.',
  resend: 'Отправить новый код',
  codeResent: 'Новый код отправлен. Старый больше не действует.',
  changeEmail: 'Изменить email',
  startAgain: 'Начать сначала',

  forgotTitle: 'Сброс пароля',
  forgotText: 'Укажите email, и мы отправим ссылку для нового пароля.',
  sendLink: 'Отправить ссылку',
  backToLogin: 'Вернуться ко входу',
  sentTitle: 'Проверьте почту',
  sentText: 'Если аккаунт с таким email есть, мы отправили на него ссылку. Она действует 30 минут.',

  resetTitle: 'Задайте новый пароль',
  resetText: 'После сохранения сессии на других устройствах закроются.',
  savePassword: 'Сохранить пароль',
  resetInvalidTitle: 'Ссылка не действует',
  requestNewLink: 'Запросить новую ссылку',

  linkTitle: 'Аккаунт с этим email уже есть',
  linkText:
    'Адрес {email} уже зарегистрирован. Чтобы подключить {provider}, подтвердите, что аккаунт ваш: войдите так, как входили раньше.',
  linkSubmit: 'Подключить {provider}',
  linkConfirmWith: 'Подтвердить через {provider}',
  linkExpiredTitle: 'Подключение не завершено',
  linkExpiredText: 'Время на подтверждение вышло. Войдите и попробуйте ещё раз.',
  or: 'или',
  chooseAnotherMethod: 'Выбрать другой способ',

  accountTitle: 'Аккаунт',
  noEmail: 'Email не указан',
  emailUnconfirmed: '{email}, не подтверждён',
  editName: 'Изменить имя',
  methodsTitle: 'Способы входа',
  emailAndPassword: 'Email и пароль',
  notConnected: 'Не подключён',
  connected: 'Подключён',
  connect: 'Подключить',
  connectProvider: 'Подключить {provider}',
  disconnect: 'Отключить',
  disconnectProvider: 'Отключить {provider}',
  lastMethod: 'Это единственный способ входа. Чтобы отключить его, сначала добавьте другой.',
  passwordNotSet: 'Пароль не задан',
  passwordNeedsEmail: 'Чтобы задать пароль, сначала подтвердите email.',
  addEmail: 'Добавить email',
  confirmEmail: 'Подтвердить email',
  setPassword: 'Задать пароль',
  change: 'Изменить',
  changePassword: 'Изменить пароль',
  signOut: 'Выйти',

  deleteAccount: 'Удалить аккаунт',
  deleteAccountText: 'Имя, email, номер телефона и подключённые способы входа удалятся навсегда.',
  deleteTitle: 'Удалить аккаунт?',
  deleteText:
    'Имя, email, номер телефона, пароль и подключённые способы входа удалятся сразу. Отменить это нельзя.',
  deleteWhich: 'Будет удалён аккаунт: {account}',
  deleteConfirm: 'Да, удалить',

  addEmailTitle: 'Добавьте email',
  confirmEmailTitle: 'Подтвердите email',
  emailText:
    'Мы отправим код на этот адрес. С подтверждённым email можно задать пароль и восстановить доступ.',
  sendCode: 'Отправить код',

  notFoundTitle: 'Страница не найдена',
  notFoundText: 'Возможно, адрес введён с ошибкой или страницу убрали.',
  toHome: 'Перейти в AuthBridge',
  failedTitle: 'Не удалось открыть страницу',

  notices: {
    passwordSaved: 'Пароль сохранён. Сессии на других устройствах закрыты.',
    emailConfirmed: 'Email подтверждён.',
    googleConnected: 'Google подключён. Теперь можно входить и через него.',
    facebookConnected: 'Facebook подключён. Теперь можно входить и через него.',
    telegramConnected: 'Telegram подключён. Теперь можно входить и через него.',
    methodDisconnected: 'Способ входа отключён.',
    nameSaved: 'Имя сохранено.',
    accountDeleted: 'Аккаунт удалён.',
  },

  fieldErrors: {
    REQUIRED: 'Заполните это поле.',
    INVALID_FULL_NAME: 'Это имя не подходит. Проверьте его: нужны обычные буквы.',
    INVALID_EMAIL: 'Проверьте адрес: он должен быть вида imya@primer.uz.',
    FULL_NAME_TOO_LONG: 'Имя должно быть не длиннее 100 символов.',
    PASSWORD_LENGTH: 'Пароль должен быть от 8 до 128 символов.',
    INVALID_PASSWORD: 'Этот пароль не подходит: нужно от 8 до 128 символов, и не только пробелы.',
    PASSWORD_MISMATCH: 'Пароли не совпадают.',
    CODE_INCOMPLETE: 'Введите 6 цифр из письма.',
  },

  tooManyAttempts: 'Слишком много попыток. Попробуйте снова через {wait}.',

  errors: {
    VALIDATION_FAILED: 'Данные не приняты. Проверьте поля и отправьте ещё раз.',
    PASSWORD_TOO_COMMON: 'Этот пароль слишком распространён. Придумайте другой.',
    INVALID_CREDENTIALS: 'Неверный email или пароль. Попробуйте ещё раз или сбросьте пароль.',
    INVALID_CODE: 'Код не подошёл. Проверьте письмо и введите ещё раз.',
    CODE_EXPIRED: 'Этот код больше не действует. Запросите новый.',
    TOO_MANY_CODES:
      'Новых кодов в этой попытке больше не будет. Введите последний или начните сначала.',
    INVALID_RESET_TOKEN: 'Ссылка устарела или уже использована. Запросите новую.',
    UNAUTHENTICATED: 'Сессия завершена. Войдите, чтобы продолжить.',
    REAUTHENTICATION_REQUIRED: 'Войдите ещё раз, чтобы продолжить.',
    ACCOUNT_CHANGED: 'В этом браузере сейчас открыт другой аккаунт. Ничего не изменилось.',
    FORBIDDEN_ORIGIN: 'Запрос не принят. Обновите страницу и попробуйте ещё раз.',
    NOT_FOUND: 'Этот запрос устарел. Начните сначала.',
    EMAIL_TAKEN:
      'Этот email подтверждён в другом аккаунте. Войдите в него или укажите другой email.',
    EMAIL_NOT_VERIFIED: 'Чтобы задать пароль, сначала подтвердите email.',
    EMAIL_ALREADY_VERIFIED: 'Email этого аккаунта уже подтверждён.',
    LAST_SIGN_IN_METHOD:
      'Это единственный способ входа. Чтобы отключить его, сначала добавьте другой.',
    TOO_MANY_ATTEMPTS: 'Слишком много попыток. Попробуйте немного позже.',
    SERVICE_BUSY: 'Сейчас слишком много запросов. Попробуйте ещё раз через несколько секунд.',
    INTERNAL_ERROR: 'У нас произошла ошибка. Попробуйте немного позже.',
    OAUTH_DENIED: 'Вы не дали разрешение. Попробуйте ещё раз или выберите другой способ.',
    OAUTH_FAILED: 'Вход через Google, Facebook или Telegram не завершился. Попробуйте ещё раз.',
    PROVIDER_UNAVAILABLE: 'Этот способ сейчас не работает. Выберите другой.',
    PHONE_REQUIRED:
      'Для входа через Telegram нужен номер телефона. Попробуйте ещё раз и разрешите передать его.',
    IDENTITY_IN_USE:
      'Этот аккаунт Google, Facebook или Telegram уже подключён к другому аккаунту AuthBridge.',
    IDENTITY_NOT_LINKED:
      'Этот аккаунт Google, Facebook или Telegram не подключён к вашему аккаунту. Выберите тот, что подключён.',
    LINK_EXPIRED:
      'Время на подтверждение вышло, способ не подключён. Его можно подключить в аккаунте, в разделе «Способы входа».',
    NETWORK_ERROR: 'Нет связи с сервером. Проверьте интернет и попробуйте ещё раз.',
    TIMEOUT: 'Сервер не ответил вовремя. Попробуйте ещё раз.',
  } satisfies Record<AppErrorCodeType, string>,
};

export type DictionaryType = typeof ru;
