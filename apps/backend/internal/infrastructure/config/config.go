// Package config reads the settings of the API from the environment.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
)

const minHMACKeyLength = 32

type Config struct {
	IsProduction bool
	HTTPAddr     string
	// PublicURL is the address people open in the browser, without a slash at the end.
	PublicURL   string
	DatabaseURL string
	CodeHMACKey []byte
	Google      Google
	Facebook    Facebook
	Telegram    Telegram
	TrustProxy  bool
	SMTP        SMTP
	MailFrom    mail.Address
}

// Google without a ClientID is not available for signing in. An empty IssuerURL means the real Google.
type Google struct {
	ClientID, ClientSecret, IssuerURL string
}

// Facebook without an AppID is not available for signing in. Empty URLs mean the real Facebook.
type Facebook struct {
	AppID, AppSecret, DialogURL, GraphURL string
	// UsesOIDC adds PKCE, a nonce and an ID token, which bind the code to the browser. Meta calls this
	// "in testing", so it can be switched off.
	UsesOIDC bool
}

// Telegram without a ClientID is not available for signing in. An empty IssuerURL means the real Telegram.
type Telegram struct {
	ClientID, ClientSecret, IssuerURL string
}

type SMTP struct {
	Host, Port, Username, Password string
}

// Load reports every problem at once, by the name of the variable and never by its value.
func Load(getenv func(string) string) (Config, error) {
	var problems []error
	report := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	required := func(name string) string {
		value := getenv(name)
		if value == "" {
			report("%s is required", name)
		}
		return value
	}

	cfg := Config{
		HTTPAddr:    required("HTTP_ADDR"),
		DatabaseURL: required("DATABASE_URL"),
		TrustProxy:  getenv("TRUST_PROXY") == "true",
		SMTP: SMTP{
			Host:     required("SMTP_HOST"),
			Port:     required("SMTP_PORT"),
			Username: getenv("SMTP_USERNAME"),
			Password: getenv("SMTP_PASSWORD"),
		},
		Google: Google{
			ClientID:     getenv("GOOGLE_CLIENT_ID"),
			ClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
			IssuerURL:    getenv("GOOGLE_ISSUER_URL"),
		},
		Facebook: Facebook{
			AppID:     getenv("FACEBOOK_APP_ID"),
			AppSecret: getenv("FACEBOOK_APP_SECRET"),
			DialogURL: getenv("FACEBOOK_DIALOG_URL"),
			GraphURL:  getenv("FACEBOOK_GRAPH_URL"),
			UsesOIDC:  getenv("FACEBOOK_OIDC") != "false",
		},
		Telegram: Telegram{
			ClientID:     getenv("TELEGRAM_CLIENT_ID"),
			ClientSecret: getenv("TELEGRAM_CLIENT_SECRET"),
			IssuerURL:    getenv("TELEGRAM_ISSUER_URL"),
		},
	}
	switch getenv("FACEBOOK_OIDC") {
	case "", "true", "false":
	default:
		report("FACEBOOK_OIDC must be true or false")
	}

	switch appEnv := required("APP_ENV"); appEnv {
	case "", "development":
	case "production":
		cfg.IsProduction = true
	default:
		report("APP_ENV must be development or production")
	}

	if publicURL := required("PUBLIC_URL"); publicURL != "" {
		parsed, err := url.Parse(publicURL)
		switch {
		case err != nil, parsed.Scheme != "http" && parsed.Scheme != "https", parsed.Host == "",
			strings.Trim(parsed.Path, "/") != "", parsed.RawQuery != "", parsed.Fragment != "":
			report("PUBLIC_URL must look like https://example.com")
		case cfg.IsProduction && parsed.Scheme != "https":
			report("PUBLIC_URL must use https in production")
		default:
			cfg.PublicURL = parsed.Scheme + "://" + parsed.Host
		}
	}

	if encodedKey := required("CODE_HMAC_KEY"); encodedKey != "" {
		key, err := base64.StdEncoding.DecodeString(encodedKey)
		if err != nil || len(key) < minHMACKeyLength {
			report("CODE_HMAC_KEY must be at least %d bytes in base64; create it with: openssl rand -base64 32", minHMACKeyLength)
		}
		cfg.CodeHMACKey = key
	}

	if mailFrom := required("MAIL_FROM"); mailFrom != "" {
		address, err := mail.ParseAddress(mailFrom)
		if err != nil {
			report("MAIL_FROM must look like 'AuthBridge <no-reply@example.com>'")
		} else {
			cfg.MailFrom = *address
		}
	}

	if (cfg.Google.ClientID == "") != (cfg.Google.ClientSecret == "") {
		report("GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET must be set together")
	}
	if (cfg.Facebook.AppID == "") != (cfg.Facebook.AppSecret == "") {
		report("FACEBOOK_APP_ID and FACEBOOK_APP_SECRET must be set together")
	}
	if (cfg.Telegram.ClientID == "") != (cfg.Telegram.ClientSecret == "") {
		report("TELEGRAM_CLIENT_ID and TELEGRAM_CLIENT_SECRET must be set together")
	}
	if cfg.IsProduction && cfg.Google.IssuerURL+cfg.Facebook.DialogURL+cfg.Facebook.GraphURL+cfg.Telegram.IssuerURL != "" {
		report("GOOGLE_ISSUER_URL, FACEBOOK_DIALOG_URL, FACEBOOK_GRAPH_URL and TELEGRAM_ISSUER_URL are not allowed in production")
	}

	return cfg, errors.Join(problems...)
}
