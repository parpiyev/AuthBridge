# Google, Facebook va Telegram kirishini sozlash

Oʻzbekcha · [Русский](oauth-setup.ru.md) · [English](oauth-setup.en.md)

Google, Meta va Telegram rasmiy hujjatlari boʻyicha tekshirilgan: 2026-12-28. Ular tugma nomlarini oʻzgartirib turadi, shuning uchun ekranda nom biroz farq qilishi mumkin.

**Qoida:** kalitlarni chatga, xatga yoki kodga yozmang. Ularning joyi bitta: `apps/backend/.env`.

## 1. Kerakli kalitlar roʻyxati

### Hozir, ishlab chiqish uchun

| `.env` dagi nom | Bu nima | Qayerdan olinadi | Maxfiymi |
| --- | --- | --- | --- |
| `GOOGLE_CLIENT_ID` | Google ilova raqami | 2-boʻlim, 4-qadam | Yoʻq |
| `GOOGLE_CLIENT_SECRET` | Google maxfiy kaliti | 2-boʻlim, 4-qadam. **Faqat bir marta koʻrsatiladi** | **Ha** |
| `FACEBOOK_APP_ID` | Meta ilova raqami | 3-boʻlim, 4-qadam | Yoʻq |
| `FACEBOOK_APP_SECRET` | Meta maxfiy kaliti | 3-boʻlim, 4-qadam | **Ha** |
| `TELEGRAM_CLIENT_ID` | Telegram kirish raqami | 4-boʻlim, 3-qadam | Yoʻq |
| `TELEGRAM_CLIENT_SECRET` | Telegram maxfiy kaliti | 4-boʻlim, 3-qadam | **Ha** |
| `CODE_HMAC_KEY` | Email kodlarini himoyalaydigan kalit | Oʻzingiz yaratasiz, 5-boʻlim | **Ha** |

Qolganlari (`DATABASE_URL`, `SMTP_*` va boshqalar) `.env.example` da mahalliy ish uchun tayyor turadi.

### Keyin, ishga tushirishdan oldin

| Nima | Qayerdan |
| --- | --- |
| Domen | Domen sotuvchisidan |
| Server va PostgreSQL paroli | Hosting provayderidan; parolni oʻzingiz yaratasiz |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | Email yuborish xizmatidan |
| Yangi `CODE_HMAC_KEY` | 5-boʻlimdagi buyruq bilan. Mahalliy kalitni serverda ishlatmang |
| Alohida Google client, Meta ilovasi va Telegram bot | Shu yoʻriqnoma boʻyicha qayta. Ishlab chiqish va haqiqiy server kalitlari alohida boʻlgani xavfsizroq |

## 2. Google

Kerak: Google akkaunt. Bu sozlash pullik emas.

### 1-qadam. Loyiha

1. [console.cloud.google.com](https://console.cloud.google.com/) ga kiring.
2. Yuqoridagi loyiha tanlagichidan **New project** ni bosing, nomini `AuthBridge` deb yozing va yarating.
3. Yuqorida aynan shu loyiha tanlanganini tekshiring.

### 2-qadam. Ilova maʼlumotlari

1. [Branding](https://console.developers.google.com/auth/branding) sahifasini oching. **Get started** chiqsa, uni bosing.
2. Toʻldiring:
   - **App name:** `AuthBridge`
   - **User support email:** foydalanuvchilar yozadigan email
   - **Audience / User type:** **External**
   - **Contact email:** Google sizga yozadigan email
3. Shartlarga rozilik berib, saqlang.
4. Logotip, bosh sahifa va siyosat havolalarini hozircha boʻsh qoldiring, ular 7-boʻlimda kerak boʻladi.

### 3-qadam. Ruxsatlar

**Data Access** boʻlimida faqat uchtasi kerak: `openid`, `userinfo.email`, `userinfo.profile`. Boshqasini qoʻshmang: ortiqcha ruxsat Google tekshiruvini talab qilishi mumkin.

### 4-qadam. Client yaratish

1. [Clients](https://console.developers.google.com/auth/clients) sahifasida **Create client** ni bosing.
2. Ilova turi: **Web application**. Nomi: `AuthBridge local`.
3. **Authorized JavaScript origins** boʻsh qoladi.
4. **Authorized redirect URIs** ga aynan shuni qoʻshing:

   ```text
   http://localhost:5173/api/v1/oauth/google/callback
   ```

5. **Create** ni bosing.
6. Oynada **Client ID** va **Client secret** chiqadi. Oynani yopmasdan ikkalasini `apps/backend/.env` ga koʻchiring: secret toʻliq holda boshqa koʻrsatilmaydi.

Secret yoʻqolsa: client sahifasida **Add secret** bilan yangisini yarating, `.env` ni yangilang, keyin eskisini **Disable** qilib oʻchiring.

### Testing holati

Ilova avval **Testing** holatida boʻladi. Bizdagi uchta oddiy ruxsat uchun bu cheklov qilmaydi: Google hujjatiga koʻra foydalanuvchilarni test roʻyxatiga qoʻshish shart emas.

## 3. Facebook (Meta)

Kerak: haqiqiy Facebook akkaunt. Biznes tasdigʻi kerak boʻlib qolsa, kompaniya hujjatlari ham soʻraladi.

### 1-qadam. Dasturchi sifatida roʻyxatdan oʻtish

[developers.facebook.com](https://developers.facebook.com/) da Facebook akkauntingiz bilan kirib, dasturchi roʻyxatidan oʻting. Telefon yoki email tasdigʻi soʻralishi mumkin.

### 2-qadam. Ilova yaratish

1. [App yaratish sahifasini](https://developers.facebook.com/apps/creation/) oching.
2. **App name:** `AuthBridge`, **contact email:** oʻzingizniki. **Next**.
3. **Use case:** **Authenticate and request data from users with Facebook Login**. **Next**.
4. **Business:** hozircha **I don't want to connect a business portfolio yet**. **Next**.
5. **Requirements** da **Next**, soʻng **Go to dashboard**.

### 3-qadam. Facebook Login sozlamasi

1. **Facebook Login → Settings** ni oching (yangi panelda **Use cases → Customize → Settings** ichida boʻlishi mumkin).
2. **Client OAuth Login**, **Web OAuth Login** va **Use Strict Mode for redirect URIs** yoqilgan boʻlsin.
3. **Valid OAuth Redirect URIs** ga qoʻshing va **Save Changes** ni bosing:

   ```text
   http://localhost:5173/api/v1/oauth/facebook/callback
   ```

   Meta `localhost` manzilini Development rejimida oʻzi ruxsat etilgan deb koʻrsatib, qabul qilmasligi mumkin. Unda bu qadamni oʻtkazib yuboring. Rasmiy sahifalarda bu aniq yozilmagan.
4. Ruxsatlar roʻyxatida `public_profile` va `email` borligini tekshiring. `email` yoʻq boʻlsa, **Add** ni bosing.

### 4-qadam. Kalitlar

**App settings → Basic** sahifasida:

- **App ID** ni `FACEBOOK_APP_ID` ga koʻchiring;
- **App secret** yonidagi **Show** ni bosib, `FACEBOOK_APP_SECRET` ga koʻchiring.

### Development holati

Ilova avval **Development** rejimida boʻladi: unga faqat ilovada roli bor odamlar kira oladi. Boshqa odam bilan sinash uchun uni **App roles** boʻlimida **Tester** qilib qoʻshing, u taklifni qabul qilishi kerak.

## 4. Telegram

Kerak: telefoningizdagi Telegram. Pullik emas. Bot uchun alohida dastur yozilmaydi: odam Telegram sahifasida botingiz nomini koʻrib tasdiqlaydi.

### 1-qadam. Bot

1. Telegram da [@BotFather](https://t.me/BotFather) ni oching (yonida koʻk tasdiq belgisi bor).
2. `/newbot` yuboring, nomini va `bot` bilan tugaydigan username ni yozing. Botingiz bor boʻlsa, shuni ishlating.
3. Botga nom va rasm qoʻying: kirishda odamlar aynan shuni koʻradi.

BotFather beradigan **bot token bizga kerak emas**. Uni hech qayerga yozmang.

### 2-qadam. Manzil

1. @BotFather ning mini ilovasini oching, botingizni tanlang va **Login Widget** boʻlimiga kiring.
2. **Redirect URIs** boʻlimida **Add a Redirect URI** ni bosib, saytning HTTPS manzilini qoʻshing. BotFather `localhost` ni qabul qilmaydi, sinash uchun manzil 6-boʻlimda olinadi.
3. **Trusted Origins** va **Native Login** boʻsh qoladi: ular brauzerdan yoki mobil ilovadan toʻgʻridan-toʻgʻri soʻrov uchun, bizda esa soʻrovni server yuboradi.

### 3-qadam. Kalitlar

Shu boʻlimdagi **Client ID** ni `TELEGRAM_CLIENT_ID` ga, **Client Secret** ni `TELEGRAM_CLIENT_SECRET` ga koʻchiring. Imzo algoritmini (Advanced) oʻzgartirmang, `RS256` qolsin: baʼzi boshqa turlari telefon raqamini bermaydi.

## 5. Kalitlarni joyiga qoʻyish

Loyiha papkasida:

```bash
cp -n apps/backend/.env.example apps/backend/.env
```

Fayl endi bor. Tasodifiy kalitni yaratib, faylga oʻzi yozadigan buyruq (kalit ekranga chiqmaydi):

```bash
sed -i '' "s|^CODE_HMAC_KEY=.*|CODE_HMAC_KEY=$(openssl rand -base64 32)|" apps/backend/.env
```

Bu macOS uchun. Linux da `sed -i ''` oʻrniga `sed -i` yozing.

Keyin faylni muharrirda ochib, Google, Facebook va Telegram ning oltita qiymatini `=` dan keyin, boʻsh joysiz yozing. `.env` Git ga tushmaydi, `.gitignore` da yozilgan.

Kalit tasodifan chatga yoki Git ga tushib qolsa, uni oʻchirib yangisini yarating. Matnni oʻchirishning oʻzi yetmaydi.

## 6. Uchala xizmat bitta manzilda (ngrok)

Telegram `localhost` ni qabul qilmaydi. ngrok bepul rejimda har hisobga bitta oʻzgarmas HTTPS manzil beradi: uni uch joyga bir marta yozasiz.

1. [ngrok.com](https://dashboard.ngrok.com/signup) da hisob oching.
2. Dasturni oʻrnating:

   ```bash
   brew install ngrok
   ```

3. ngrok panelidagi **Your Authtoken** sahifasidan tokenni olib, terminalda `ngrok config add-authtoken TOKEN` buyrugʻini bajaring. Token maxfiy, chatga yozmang.
4. Panelning **Domains** boʻlimidan oʻz manzilingizni oling. U `nom.ngrok-free.dev` yoki `nom.ngrok-free.app` ga oʻxshaydi. Quyida `NGROK` oʻrniga shuni yozing.
5. `apps/backend/.env` da `PUBLIC_URL` qatorini almashtiring. Boshida `https://` boʻlsin, oxirida `/` boʻlmasin:

   ```text
   PUBLIC_URL=https://NGROK
   ```

6. Qaytish manzillarini qoʻshing (Google dagi `localhost` manzili ham qolaversin):

   | Qayerda | Manzil |
   | --- | --- |
   | Google → Clients → Authorized redirect URIs | `https://NGROK/api/v1/oauth/google/callback` |
   | Facebook Login → Settings → Valid OAuth Redirect URIs | `https://NGROK/api/v1/oauth/facebook/callback` |
   | BotFather → Login Widget → Redirect URIs | `https://NGROK/api/v1/oauth/telegram/callback` |

7. `make dev` ni yoqing va faqat `https://NGROK` manzilini oching, `localhost` ni emas. Birinchi marta ngrok ogohlantirish sahifasi chiqadi: **Visit** ni bosing, u 7 kun qayta chiqmaydi.

Bilish kerak:

- `make dev` ishlab turganda manzilni bilgan har kim saytni ocha oladi.
- Bepul rejimda oyiga 1 GB va 20 000 ta soʻrov beriladi.
- Bu rejimda sayt yigʻilgan holda ochiladi: kod oʻzgarsa, `make dev` ni qayta yoqing.
- `PUBLIC_URL=http://localhost:5173` ga qaytarilsa, `make dev` avvalgidek faqat kompyuteringizda ishlaydi, Telegram ishlamaydi.

## 7. Ishga tushirishdan oldin

Domen va `docs/legal/` sahifalari internetda ochilgandan keyin bajariladi. `DOMEN` oʻrniga oʻz domeningizni yozing.

### Google

1. Domenni [Search Console](https://search.google.com/search-console) da tasdiqlang.
2. **Branding** da **Authorized domains** ga domenni qoʻshing va havolalarni yozing:
   - bosh sahifa: `https://DOMEN/`
   - maxfiylik: `https://DOMEN/privacy`
   - shartlar: `https://DOMEN/terms`
3. Bosh sahifa ilova nima qilishini tushuntirsin va maxfiylik siyosatiga havola bersin. Faqat kirish formasi yetmaydi.
4. Yangi client yarating (`AuthBridge production`), manzil: `https://DOMEN/api/v1/oauth/google/callback`.
5. **Audience** da **Publish app** ni bosing.
6. Ilova nomi va logotipi koʻrinishi uchun **Verify branding** ni bosing (logotip 120 × 120 px, 1 MB gacha). Tasdiqdan keyin 7 kun ichida **Publish branding** ni bosing. Tasdiqsiz ham kirish ishlaydi, lekin odamlarga nom oʻrniga domen koʻrinadi.

### Meta

1. **App settings → Basic** ni toʻldiring:
   - **Privacy Policy URL:** `https://DOMEN/privacy`
   - **Terms of Service URL:** `https://DOMEN/terms`
   - **User data deletion:** **Data deletion instructions URL** ni tanlab, `https://DOMEN/data-deletion`
   - **App icon**, **Category**, aloqa emaili
2. **Valid OAuth Redirect URIs:** `https://DOMEN/api/v1/oauth/facebook/callback`.
3. `email` va `public_profile` ni **Advanced Access** ga oʻtkazing.
4. Rejimni **Live** ga oʻtkazing.

**Bu yerda noaniqlik bor.** Meta ning bir sahifasida `email` va `public_profile` tekshiruvsiz beriladi deyilgan, boshqasida Advanced Access uchun biznes tasdigʻi shart deyilgan. Aniq javobni ilovangiz paneli koʻrsatadi. Shuning uchun ilovani hoziroq yarating va **App Review → Permissions and features** da `email` yonida nima talab qilinayotganini koʻring. Biznes tasdigʻi soʻralsa, uni darhol boshlang.

### Telegram

Haqiqiy sayt uchun alohida bot oching va uning **Redirect URIs** boʻlimiga `https://DOMEN/api/v1/oauth/telegram/callback` ni qoʻshing.

## 8. Xato chiqsa

| Xato | Sababi |
| --- | --- |
| Google: `redirect_uri_mismatch` | Manzil harfma-harf bir xil emas: `http/https`, port yoki oxiridagi `/` ni tekshiring. Oʻzgarish 5 daqiqadan bir necha soatgacha kuchga kiradi |
| Facebook: "URL blocked" | Manzil **Valid OAuth Redirect URIs** da yoʻq |
| Facebook: ilova mavjud emas yoki faol emas | Ilova Development rejimida, odamda esa rol yoʻq |
| Telegram: manzil yoki domen xatosi | Qaytish manzili **Redirect URIs** roʻyxatida yoʻq yoki harfma-harf bir xil emas |
| "Telefon raqami kerak" xabari | Odam Telegram sahifasida raqamga ruxsat bermagan. Qayta urinib, ruxsat berishi kerak |
| "Kirish oxiriga yetmadi" xabari | Koʻpincha kirish `localhost` da boshlangan. Faqat `PUBLIC_URL` dagi manzilni oching |
| Email kelmadi (Facebook) | Odam email ruxsatini bermagan yoki uning akkauntida email yoʻq. Bizda bu xato emas, hisob emailsiz ochiladi |

## Manbalar

- [Google: OAuth client](https://support.google.com/cloud/answer/15549257), [Branding](https://support.google.com/cloud/answer/15549049), [Audience](https://support.google.com/cloud/answer/15549945), [OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)
- [Meta: ilova yaratish](https://developers.facebook.com/docs/development/create-an-app/), [Basic settings](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/basic-settings), [Login xavfsizligi](https://developers.facebook.com/docs/facebook-login/security), [Access levels](https://developers.facebook.com/docs/graph-api/overview/access-levels/), [Data deletion](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/data-deletion-callback)
- [Telegram Login](https://core.telegram.org/bots/telegram-login)
