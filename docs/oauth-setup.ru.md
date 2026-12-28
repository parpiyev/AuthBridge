# Настройка входа через Google, Facebook и Telegram

[Oʻzbekcha](oauth-setup.uz.md) · Русский · [English](oauth-setup.en.md)

Проверено по официальной документации Google, Meta и Telegram 2026-12-28. Названия кнопок иногда меняются, поэтому на экране они могут немного отличаться.

**Правило:** не пишите ключи в чат, письма или код. Их место только одно: `apps/backend/.env`.

## 1. Какие ключи нужны

### Сейчас, для разработки

| Имя в `.env` | Что это | Где взять | Секретный |
| --- | --- | --- | --- |
| `GOOGLE_CLIENT_ID` | Идентификатор приложения Google | Раздел 2, шаг 4 | Нет |
| `GOOGLE_CLIENT_SECRET` | Секретный ключ Google | Раздел 2, шаг 4. **Показывается только один раз** | **Да** |
| `FACEBOOK_APP_ID` | Идентификатор приложения Meta | Раздел 3, шаг 4 | Нет |
| `FACEBOOK_APP_SECRET` | Секретный ключ Meta | Раздел 3, шаг 4 | **Да** |
| `TELEGRAM_CLIENT_ID` | Идентификатор входа Telegram | Раздел 4, шаг 3 | Нет |
| `TELEGRAM_CLIENT_SECRET` | Секретный ключ Telegram | Раздел 4, шаг 3 | **Да** |
| `CODE_HMAC_KEY` | Ключ, который защищает коды из писем | Создаёте сами, раздел 5 | **Да** |

Остальное (`DATABASE_URL`, `SMTP_*` и другие) уже готово для локальной работы в `.env.example`.

### Потом, перед запуском

| Что | Откуда |
| --- | --- |
| Домен | У регистратора доменов |
| Сервер и пароль PostgreSQL | У хостинг-провайдера; пароль создаёте сами |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | У сервиса отправки писем |
| Новый `CODE_HMAC_KEY` | Командой из раздела 5. Не используйте локальный ключ на сервере |
| Отдельные Google client, приложение Meta и бот Telegram | Снова по этой инструкции. Безопаснее держать ключи разработки и рабочего сервера раздельно |

## 2. Google

Нужен аккаунт Google. Настройка бесплатная.

### Шаг 1. Проект

1. Откройте [console.cloud.google.com](https://console.cloud.google.com/).
2. В списке проектов вверху нажмите **New project**, назовите проект `AuthBridge` и создайте его.
3. Проверьте, что вверху выбран именно этот проект.

### Шаг 2. Данные приложения

1. Откройте страницу [Branding](https://console.developers.google.com/auth/branding). Если появится **Get started**, нажмите.
2. Заполните:
   - **App name:** `AuthBridge`
   - **User support email:** email, на который будут писать пользователи
   - **Audience / User type:** **External**
   - **Contact email:** email, на который вам будет писать Google
3. Примите условия и сохраните.
4. Логотип, главную страницу и ссылки на политику пока оставьте пустыми, они понадобятся в разделе 7.

### Шаг 3. Разрешения

В **Data Access** нужны только три: `openid`, `userinfo.email`, `userinfo.profile`. Другие не добавляйте: лишнее разрешение может потребовать проверки Google.

### Шаг 4. Создание client

1. На странице [Clients](https://console.developers.google.com/auth/clients) нажмите **Create client**.
2. Тип приложения: **Web application**. Название: `AuthBridge local`.
3. **Authorized JavaScript origins** оставьте пустым.
4. В **Authorized redirect URIs** добавьте ровно это:

   ```text
   http://localhost:5173/api/v1/oauth/google/callback
   ```

5. Нажмите **Create**.
6. В окне появятся **Client ID** и **Client secret**. Не закрывая окно, скопируйте оба в `apps/backend/.env`: полностью секрет больше не покажут.

Если секрет потерян, создайте новый кнопкой **Add secret** на странице client, обновите `.env`, затем отключите старый кнопкой **Disable**.

### Статус Testing

Сначала приложение находится в статусе **Testing**. Трём нашим простым разрешениям это не мешает: по документации Google добавлять пользователей в список тестировщиков не нужно.

## 3. Facebook (Meta)

Нужен настоящий аккаунт Facebook. Если потребуется подтверждение бизнеса, попросят и документы компании.

### Шаг 1. Регистрация разработчика

Войдите со своим аккаунтом Facebook на [developers.facebook.com](https://developers.facebook.com/) и зарегистрируйтесь как разработчик. Могут попросить подтвердить телефон или email.

### Шаг 2. Создание приложения

1. Откройте [страницу создания приложения](https://developers.facebook.com/apps/creation/).
2. **App name:** `AuthBridge`, **contact email:** ваш. **Next**.
3. **Use case:** **Authenticate and request data from users with Facebook Login**. **Next**.
4. **Business:** пока **I don't want to connect a business portfolio yet**. **Next**.
5. На **Requirements** нажмите **Next**, затем **Go to dashboard**.

### Шаг 3. Настройка Facebook Login

1. Откройте **Facebook Login → Settings** (в новой панели может быть внутри **Use cases → Customize → Settings**).
2. **Client OAuth Login**, **Web OAuth Login** и **Use Strict Mode for redirect URIs** должны быть включены.
3. Добавьте в **Valid OAuth Redirect URIs** и нажмите **Save Changes**:

   ```text
   http://localhost:5173/api/v1/oauth/facebook/callback
   ```

   Meta может не принять адрес `localhost` и сообщить, что в режиме Development он разрешён автоматически. Тогда пропустите этот шаг. На официальных страницах это прямо не написано.
4. Проверьте, что в списке разрешений есть `public_profile` и `email`. Если `email` нет, нажмите **Add**.

### Шаг 4. Ключи

На странице **App settings → Basic**:

- скопируйте **App ID** в `FACEBOOK_APP_ID`;
- нажмите **Show** рядом с **App secret** и скопируйте его в `FACEBOOK_APP_SECRET`.

### Режим Development

Сначала приложение находится в режиме **Development**: войти могут только люди с ролью в приложении. Чтобы проверить с другим человеком, добавьте его в **App roles** как **Tester**, он должен принять приглашение.

## 4. Telegram

Нужен Telegram на телефоне. Это бесплатно. Отдельную программу для бота писать не нужно: человек видит имя бота на странице Telegram и подтверждает вход.

### Шаг 1. Бот

1. Откройте в Telegram [@BotFather](https://t.me/BotFather) (рядом с именем синяя галочка).
2. Отправьте `/newbot`, затем имя и username, который заканчивается на `bot`. Если бот уже есть, используйте его.
3. Задайте боту имя и картинку: именно их люди видят при входе.

**Токен бота**, который даёт BotFather, **не нужен**. Никуда его не записывайте.

### Шаг 2. Адрес

1. Откройте мини-приложение BotFather, выберите бота и перейдите в **Login Widget**.
2. В разделе **Redirect URIs** нажмите **Add a Redirect URI** и добавьте https-адрес сайта. BotFather не принимает `localhost`, адрес для проверки описан в разделе 6.
3. **Trusted Origins** и **Native Login** оставьте пустыми: они для запросов прямо из браузера или мобильного приложения, а здесь запрос отправляет сервер.

### Шаг 3. Ключи

В этом же разделе скопируйте **Client ID** в `TELEGRAM_CLIENT_ID`, а **Client Secret** в `TELEGRAM_CLIENT_SECRET`. Алгоритм подписи (Advanced) не меняйте, оставьте `RS256`: некоторые другие не дают номер телефона.

## 5. Куда записать ключи

В папке проекта:

```bash
cp -n apps/backend/.env.example apps/backend/.env
```

Файл готов. Эта команда создаёт случайный ключ и сама записывает его в файл, не показывая на экране:

```bash
sed -i '' "s|^CODE_HMAC_KEY=.*|CODE_HMAC_KEY=$(openssl rand -base64 32)|" apps/backend/.env
```

Это для macOS. В Linux вместо `sed -i ''` пишите `sed -i`.

Затем откройте файл в редакторе и впишите шесть значений Google, Facebook и Telegram после `=`, без пробелов. `.env` не попадает в Git, он указан в `.gitignore`.

Если ключ случайно попал в чат или в Git, отзовите его и создайте новый. Просто удалить текст недостаточно.

## 6. Все три сервиса на одном адресе (ngrok)

Telegram не принимает `localhost`. На бесплатном тарифе ngrok даёт каждому аккаунту один постоянный https-адрес: его нужно один раз добавить в трёх местах.

1. Создайте аккаунт на [ngrok.com](https://dashboard.ngrok.com/signup).
2. Установите программу:

   ```bash
   brew install ngrok
   ```

3. Возьмите токен на странице **Your Authtoken** в панели ngrok и выполните в терминале `ngrok config add-authtoken TOKEN`. Токен секретный, не пишите его в чат.
4. Найдите свой адрес в разделе **Domains** панели. Он похож на `name.ngrok-free.dev` или `name.ngrok-free.app`. Ниже подставляйте его вместо `NGROK`.
5. Замените строку `PUBLIC_URL` в `apps/backend/.env`. В начале должно быть `https://`, в конце не должно быть `/`:

   ```text
   PUBLIC_URL=https://NGROK
   ```

6. Добавьте адреса возврата (адрес `localhost` в Google тоже оставьте):

   | Где | Адрес |
   | --- | --- |
   | Google → Clients → Authorized redirect URIs | `https://NGROK/api/v1/oauth/google/callback` |
   | Facebook Login → Settings → Valid OAuth Redirect URIs | `https://NGROK/api/v1/oauth/facebook/callback` |
   | BotFather → Login Widget → Redirect URIs | `https://NGROK/api/v1/oauth/telegram/callback` |

7. Запустите `make dev` и открывайте только `https://NGROK`, а не `localhost`. В первый раз ngrok покажет страницу с предупреждением: нажмите **Visit**, и 7 дней она не появится.

Полезно знать:

- Пока работает `make dev`, сайт может открыть любой, кто знает адрес.
- На бесплатном тарифе даётся 1 ГБ и 20 000 запросов в месяц.
- В этом режиме открывается собранный сайт: после изменения кода перезапустите `make dev`.
- Если вернуть `PUBLIC_URL=http://localhost:5173`, `make dev` снова работает только на вашем компьютере, а Telegram не работает.

## 7. Перед запуском

Это делается, когда домен и страницы из `docs/legal/` уже открываются в интернете. Вместо `DOMAIN` пишите свой домен.

### Google

1. Подтвердите домен в [Search Console](https://search.google.com/search-console).
2. В **Branding** добавьте домен в **Authorized domains** и укажите ссылки:
   - главная страница: `https://DOMAIN/`
   - конфиденциальность: `https://DOMAIN/privacy`
   - условия: `https://DOMAIN/terms`
3. Главная страница должна объяснять, что делает приложение, и ссылаться на политику конфиденциальности. Одной формы входа недостаточно.
4. Создайте новый client (`AuthBridge production`) с адресом `https://DOMAIN/api/v1/oauth/google/callback`.
5. В **Audience** нажмите **Publish app**.
6. Чтобы показывались название и логотип, нажмите **Verify branding** (логотип 120 × 120 px, до 1 МБ). После одобрения в течение 7 дней нажмите **Publish branding**. Вход работает и без одобрения, но вместо названия люди видят домен.

### Meta

1. Заполните **App settings → Basic**:
   - **Privacy Policy URL:** `https://DOMAIN/privacy`
   - **Terms of Service URL:** `https://DOMAIN/terms`
   - **User data deletion:** выберите **Data deletion instructions URL** и укажите `https://DOMAIN/data-deletion`
   - **App icon**, **Category**, контактный email
2. **Valid OAuth Redirect URIs:** `https://DOMAIN/api/v1/oauth/facebook/callback`.
3. Переведите `email` и `public_profile` на **Advanced Access**.
4. Переключите режим на **Live**.

**Здесь есть неясность.** На одной странице Meta написано, что `email` и `public_profile` даются без проверки, на другой, что для Advanced Access обязательно подтверждение бизнеса. Точный ответ показывает панель вашего приложения. Поэтому создайте приложение заранее и посмотрите в **App Review → Permissions and features**, что требуется рядом с `email`. Если просят подтвердить бизнес, начните сразу.

### Telegram

Для настоящего сайта создайте отдельного бота и добавьте `https://DOMAIN/api/v1/oauth/telegram/callback` в его **Redirect URIs**.

## 8. Если появилась ошибка

| Ошибка | Причина |
| --- | --- |
| Google: `redirect_uri_mismatch` | Адрес не совпадает буква в букву: проверьте `http/https`, порт и `/` в конце. Изменение вступает в силу от 5 минут до нескольких часов |
| Facebook: "URL blocked" | Адреса нет в **Valid OAuth Redirect URIs** |
| Facebook: приложение не существует или неактивно | Приложение в режиме Development, а у человека нет роли |
| Telegram: ошибка адреса или домена | Адреса возврата нет в **Redirect URIs** или он не совпадает буква в букву |
| Сообщение, что нужен номер телефона | Человек не разрешил передать номер на странице Telegram. Нужно попробовать снова и разрешить |
| Сообщение, что вход не завершён | Чаще всего вход начат на `localhost`. Открывайте только адрес из `PUBLIC_URL` |
| Email не пришёл (Facebook) | Человек не разрешил передать email или в его аккаунте его нет. Здесь это не ошибка, аккаунт откроется без email |

## Источники

- [Google: OAuth client](https://support.google.com/cloud/answer/15549257), [Branding](https://support.google.com/cloud/answer/15549049), [Audience](https://support.google.com/cloud/answer/15549945), [OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)
- [Meta: создание приложения](https://developers.facebook.com/docs/development/create-an-app/), [Basic settings](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/basic-settings), [Безопасность Login](https://developers.facebook.com/docs/facebook-login/security), [Access levels](https://developers.facebook.com/docs/graph-api/overview/access-levels/), [Data deletion](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/data-deletion-callback)
- [Telegram Login](https://core.telegram.org/bots/telegram-login)
