# AuthBridge

Sign-up and sign-in with **Google**, **Facebook**, **Telegram**, or **email and password**. Four ways, one account.

Go backend, React frontend, PostgreSQL. The interface is responsive and speaks Uzbek, Russian and English.

![Sign-in page on a computer](docs/images/sign-in-desktop.png)

<img src="docs/images/sign-in-mobile.png" alt="Sign-in page on a phone" width="280">

## What it does

- **Google, Facebook, Telegram.** A new person gets an account and is signed in at once, with no separate sign-up step.
- **Email and password.** The address is confirmed with a six-digit code; a forgotten password is reset by email.
- **One account, several methods.** The account page connects and disconnects them. The last one cannot be removed.
- **No silent merging.** When an email already belongs to an account, its owner has to prove it before a new method is connected.
- **Account page.** Name, email, password, sign-in methods, and deleting the account together with its personal data.

Telegram works through its official OpenID Connect sign-in and your own bot. It gives a phone number instead of an email, and the number is required.

## Security

- Passwords are hashed with Argon2id. Session tokens are stored only as SHA-256, one-time codes as HMAC.
- Sessions live in an `HttpOnly`, `SameSite=Lax` cookie, `Secure` in production. There are no tokens in `localStorage` or URLs.
- OAuth uses the authorization code flow with PKCE, a `state` bound to the browser, and ID token verification.
- Sign-in, codes and password resets are rate limited, and answers do not reveal whether an email is registered.

The internal review and the state of its findings are in [docs/security-review.md](docs/security-review.md). It is not an independent audit.

## Quick start

You need Go 1.27, Node.js 22.12 or newer, pnpm 12 and Docker.

```bash
make setup
```

This installs the dependencies, creates `apps/backend/.env`, starts PostgreSQL and Mailpit, and prepares the database.

### Without real keys

```bash
./scripts/dev-fake.sh
```

The whole app runs with a local stand-in for the three providers. Open <http://localhost:5173>; outgoing emails arrive at <http://localhost:8025>.

### With real keys

1. Fill in `apps/backend/.env`. `CODE_HMAC_KEY` is always needed, the provider keys only for the providers you use. [docs/oauth-setup.en.md](docs/oauth-setup.en.md) explains where every key comes from.
2. Run `make dev` and open the address from `PUBLIC_URL`.

A provider without keys is unavailable; the others keep working. Telegram does not accept `localhost`, so it needs an https address: section 6 of the same guide shows how to get a free one from ngrok.

Never commit `.env`. It is in `.gitignore`.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Backend and frontend together |
| `make test` | Unit tests |
| `make test-int` | Integration tests against a real PostgreSQL |
| `make test-e2e` | Whole flows in the installed Google Chrome, phone and desktop sizes |
| `make generate` | Types from the API contract and code from the SQL queries |
| `make migrate` | Database migrations |
| `make down` | Stops the containers |

## Structure

```text
apps/backend/            Go API: chi, pgx, sqlc, goose
apps/frontend/           React 19, Vite, TypeScript, plain CSS
packages/api-contract/   openapi.yaml, the only source of request and response types
docs/                    specification, key setup, legal texts, reviews
docker/                  local containers, nginx configuration for the built site
scripts/                 development scripts
```

The API contract is written first, and both the Go and the TypeScript types are generated from it.

## Documentation

The specification and the reviews are in Uzbek.

- [Specification](docs/tz.md)
- Getting the Google, Facebook and Telegram keys: [English](docs/oauth-setup.en.md), [Russian](docs/oauth-setup.ru.md), [Uzbek](docs/oauth-setup.uz.md)
- [API contract](packages/api-contract/openapi.yaml)
- [Design system](apps/frontend/DESIGN.md) (English)
- [Privacy policy, data deletion and terms](docs/legal/README.md), in three languages

## Before production

- Replace the `{{...}}` placeholders in `docs/legal/` and have a lawyer read the texts.
- Set up a domain with https, an SMTP server and new keys; do not reuse the development ones.
- There is no deployment setup yet beyond the nginx configuration.
