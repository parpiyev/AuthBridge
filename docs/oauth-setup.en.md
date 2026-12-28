# Setting up Google, Facebook and Telegram sign-in

[Oʻzbekcha](oauth-setup.uz.md) · [Русский](oauth-setup.ru.md) · English

Checked against the official Google, Meta and Telegram documentation on 2026-12-28. They rename their buttons from time to time, so a name on your screen may differ slightly.

**Rule:** never put keys in a chat, an email or the code. They belong in one place only: `apps/backend/.env`.

## 1. The keys you need

### Now, for development

| Name in `.env` | What it is | Where to get it | Secret |
| --- | --- | --- | --- |
| `GOOGLE_CLIENT_ID` | Google app ID | Section 2, step 4 | No |
| `GOOGLE_CLIENT_SECRET` | Google secret key | Section 2, step 4. **Shown only once** | **Yes** |
| `FACEBOOK_APP_ID` | Meta app ID | Section 3, step 4 | No |
| `FACEBOOK_APP_SECRET` | Meta secret key | Section 3, step 4 | **Yes** |
| `TELEGRAM_CLIENT_ID` | Telegram sign-in ID | Section 4, step 3 | No |
| `TELEGRAM_CLIENT_SECRET` | Telegram secret key | Section 4, step 3 | **Yes** |
| `CODE_HMAC_KEY` | The key that protects the email codes | You create it, section 5 | **Yes** |

The rest (`DATABASE_URL`, `SMTP_*` and others) is ready for local work in `.env.example`.

### Later, before launch

| What | Where from |
| --- | --- |
| Domain | A domain registrar |
| Server and PostgreSQL password | A hosting provider; you create the password |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `MAIL_FROM` | An email delivery service |
| A new `CODE_HMAC_KEY` | The command in section 5. Do not use the local key on the server |
| A separate Google client, Meta app and Telegram bot | This guide again. It is safer to keep development and production keys apart |

## 2. Google

You need a Google account. The setup is free.

### Step 1. Project

1. Open [console.cloud.google.com](https://console.cloud.google.com/).
2. In the project picker at the top press **New project**, name it `AuthBridge` and create it.
3. Check that this project is the one selected at the top.

### Step 2. App details

1. Open the [Branding](https://console.developers.google.com/auth/branding) page. Press **Get started** if it appears.
2. Fill in:
   - **App name:** `AuthBridge`
   - **User support email:** the email your users can write to
   - **Audience / User type:** **External**
   - **Contact email:** the email Google writes to you at
3. Accept the terms and save.
4. Leave the logo, home page and policy links empty for now; section 7 needs them.

### Step 3. Permissions

Only three are needed in **Data Access**: `openid`, `userinfo.email` and `userinfo.profile`. Do not add others: an extra permission may require a review by Google.

### Step 4. Creating the client

1. On the [Clients](https://console.developers.google.com/auth/clients) page press **Create client**.
2. Application type: **Web application**. Name: `AuthBridge local`.
3. Leave **Authorized JavaScript origins** empty.
4. Add exactly this to **Authorized redirect URIs**:

   ```text
   http://localhost:5173/api/v1/oauth/google/callback
   ```

5. Press **Create**.
6. A window shows the **Client ID** and **Client secret**. Copy both to `apps/backend/.env` before closing it: the full secret is not shown again.

If you lose the secret, create a new one with **Add secret** on the client page, update `.env`, then **Disable** the old one.

### Testing status

At first the app is in **Testing**. This does not limit our three basic permissions: according to Google's documentation, users do not have to be added to the test list.

## 3. Facebook (Meta)

You need a real Facebook account. If business verification turns out to be required, company documents are asked for too.

### Step 1. Registering as a developer

Sign in with your Facebook account at [developers.facebook.com](https://developers.facebook.com/) and register as a developer. You may be asked to confirm a phone number or email.

### Step 2. Creating the app

1. Open the [app creation page](https://developers.facebook.com/apps/creation/).
2. **App name:** `AuthBridge`, **contact email:** your own. **Next**.
3. **Use case:** **Authenticate and request data from users with Facebook Login**. **Next**.
4. **Business:** for now **I don't want to connect a business portfolio yet**. **Next**.
5. Press **Next** on **Requirements**, then **Go to dashboard**.

### Step 3. Facebook Login settings

1. Open **Facebook Login → Settings** (in the new dashboard it may be under **Use cases → Customize → Settings**).
2. **Client OAuth Login**, **Web OAuth Login** and **Use Strict Mode for redirect URIs** must be on.
3. Add to **Valid OAuth Redirect URIs**, then press **Save Changes**:

   ```text
   http://localhost:5173/api/v1/oauth/facebook/callback
   ```

   Meta may refuse a `localhost` address and say that it is allowed automatically in Development mode. Skip this step then. The official pages do not state this clearly.
4. Check that `public_profile` and `email` are in the list of permissions. If `email` is missing, press **Add**.

### Step 4. Keys

On **App settings → Basic**:

- copy the **App ID** to `FACEBOOK_APP_ID`;
- press **Show** next to **App secret** and copy it to `FACEBOOK_APP_SECRET`.

### Development mode

At first the app is in **Development** mode: only people with a role in the app can sign in. To test with somebody else, add them as a **Tester** in **App roles**; they have to accept the invitation.

## 4. Telegram

You need Telegram on your phone. It is free. The bot needs no program of its own: people see its name on Telegram's page and confirm.

### Step 1. Bot

1. Open [@BotFather](https://t.me/BotFather) in Telegram (it has a blue verification mark).
2. Send `/newbot`, then a name and a username that ends in `bot`. If you already have a bot, use it.
3. Give the bot a name and a picture: this is what people see when they sign in.

The **bot token** BotFather gives you **is not needed**. Do not write it down anywhere.

### Step 2. Address

1. Open BotFather's mini app, choose your bot and go to **Login Widget**.
2. Under **Redirect URIs** press **Add a Redirect URI** and add the https address of the site. BotFather does not accept `localhost`; section 6 shows how to get an address for testing.
3. Leave **Trusted Origins** and **Native Login** empty: they are for requests made directly by a browser or a mobile app, while here the server makes them.

### Step 3. Keys

In the same section copy the **Client ID** to `TELEGRAM_CLIENT_ID` and the **Client Secret** to `TELEGRAM_CLIENT_SECRET`. Do not change the signing algorithm (Advanced), leave `RS256`: some of the others do not give the phone number.

## 5. Putting the keys in place

In the project folder:

```bash
cp -n apps/backend/.env.example apps/backend/.env
```

The file now exists. This command creates a random key and writes it to the file without showing it on the screen:

```bash
sed -i '' "s|^CODE_HMAC_KEY=.*|CODE_HMAC_KEY=$(openssl rand -base64 32)|" apps/backend/.env
```

This is for macOS. On Linux write `sed -i` instead of `sed -i ''`.

Then open the file in an editor and write the six Google, Facebook and Telegram values after `=`, without spaces. `.env` does not get into Git, it is listed in `.gitignore`.

If a key ends up in a chat or in Git by accident, revoke it and create a new one. Deleting the text is not enough.

## 6. All three providers at one address (ngrok)

Telegram does not accept `localhost`. On its free plan ngrok gives every account one permanent https address: you add it in three places once.

1. Create an account at [ngrok.com](https://dashboard.ngrok.com/signup).
2. Install the program:

   ```bash
   brew install ngrok
   ```

3. Take the token from the **Your Authtoken** page of the ngrok dashboard and run `ngrok config add-authtoken TOKEN` in a terminal. The token is secret, do not post it in a chat.
4. Find your address under **Domains** in the dashboard. It looks like `name.ngrok-free.dev` or `name.ngrok-free.app`. Write it instead of `NGROK` below.
5. Change the `PUBLIC_URL` line in `apps/backend/.env`. It starts with `https://` and has no `/` at the end:

   ```text
   PUBLIC_URL=https://NGROK
   ```

6. Add the return addresses (keep the `localhost` one in Google too):

   | Where | Address |
   | --- | --- |
   | Google → Clients → Authorized redirect URIs | `https://NGROK/api/v1/oauth/google/callback` |
   | Facebook Login → Settings → Valid OAuth Redirect URIs | `https://NGROK/api/v1/oauth/facebook/callback` |
   | BotFather → Login Widget → Redirect URIs | `https://NGROK/api/v1/oauth/telegram/callback` |

7. Run `make dev` and open only `https://NGROK`, not `localhost`. The first time ngrok shows a warning page: press **Visit**, and it stays away for 7 days.

Good to know:

- While `make dev` is running, anybody who knows the address can open the site.
- The free plan includes 1 GB and 20,000 requests a month.
- In this mode the built site is served: after changing the code, restart `make dev`.
- With `PUBLIC_URL=http://localhost:5173` again, `make dev` works only on your computer, as before, and Telegram does not work.

## 7. Before launch

Do this once the domain and the pages from `docs/legal/` are online. Write your own domain instead of `DOMAIN`.

### Google

1. Verify the domain in [Search Console](https://search.google.com/search-console).
2. In **Branding** add the domain to **Authorized domains** and fill in the links:
   - home page: `https://DOMAIN/`
   - privacy: `https://DOMAIN/privacy`
   - terms: `https://DOMAIN/terms`
3. The home page has to explain what the app does and link to the privacy policy. A sign-in form alone is not enough.
4. Create a new client (`AuthBridge production`) with the address `https://DOMAIN/api/v1/oauth/google/callback`.
5. Press **Publish app** in **Audience**.
6. To show the app's name and logo, press **Verify branding** (the logo is 120 × 120 px, up to 1 MB). After approval press **Publish branding** within 7 days. Sign-in works without the approval too, but people see the domain instead of the name.

### Meta

1. Fill in **App settings → Basic**:
   - **Privacy Policy URL:** `https://DOMAIN/privacy`
   - **Terms of Service URL:** `https://DOMAIN/terms`
   - **User data deletion:** choose **Data deletion instructions URL** and enter `https://DOMAIN/data-deletion`
   - **App icon**, **Category**, contact email
2. **Valid OAuth Redirect URIs:** `https://DOMAIN/api/v1/oauth/facebook/callback`.
3. Move `email` and `public_profile` to **Advanced Access**.
4. Switch the mode to **Live**.

**This part is unclear.** One Meta page says that `email` and `public_profile` are given without a review, another says that Advanced Access requires business verification. Your app's dashboard shows the real answer. So create the app early and look at what is required next to `email` in **App Review → Permissions and features**. If it asks for business verification, start it right away.

### Telegram

Create a separate bot for the real site and add `https://DOMAIN/api/v1/oauth/telegram/callback` to its **Redirect URIs**.

## 8. If something goes wrong

| Error | Reason |
| --- | --- |
| Google: `redirect_uri_mismatch` | The address does not match letter for letter: check `http/https`, the port and a `/` at the end. A change takes from 5 minutes to a few hours to work |
| Facebook: "URL blocked" | The address is not in **Valid OAuth Redirect URIs** |
| Facebook: the app does not exist or is not active | The app is in Development mode and the person has no role in it |
| Telegram: an address or domain error | The return address is not in **Redirect URIs** or does not match letter for letter |
| The message that a phone number is needed | The person did not allow the number on Telegram's page. They have to try again and allow it |
| The message that sign-in was not finished | Usually sign-in was started at `localhost`. Open only the address from `PUBLIC_URL` |
| No email came (Facebook) | The person did not allow it, or their account has none. This is not an error here, the account is opened without an email |

## Sources

- [Google: OAuth client](https://support.google.com/cloud/answer/15549257), [Branding](https://support.google.com/cloud/answer/15549049), [Audience](https://support.google.com/cloud/answer/15549945), [OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)
- [Meta: creating an app](https://developers.facebook.com/docs/development/create-an-app/), [Basic settings](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/basic-settings), [Login security](https://developers.facebook.com/docs/facebook-login/security), [Access levels](https://developers.facebook.com/docs/graph-api/overview/access-levels/), [Data deletion](https://developers.facebook.com/docs/development/create-an-app/app-dashboard/data-deletion-callback)
- [Telegram Login](https://core.telegram.org/bots/telegram-login)
