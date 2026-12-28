package config

import (
	"maps"
	"strings"
	"testing"
)

func validEnvironment() map[string]string {
	return map[string]string{
		"APP_ENV": "development", "HTTP_ADDR": ":8080", "PUBLIC_URL": "http://localhost:5173/",
		"DATABASE_URL": "postgres://localhost/x", "CODE_HMAC_KEY": strings.Repeat("A", 43) + "=",
		"SMTP_HOST": "localhost", "SMTP_PORT": "1025", "MAIL_FROM": "AuthBridge <no-reply@authbridge.test>",
	}
}

func load(environment map[string]string) (Config, error) {
	return Load(func(name string) string { return environment[name] })
}

func TestLoad(t *testing.T) {
	cfg, err := load(validEnvironment())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PublicURL != "http://localhost:5173" || cfg.IsProduction || len(cfg.CodeHMACKey) != 32 ||
		cfg.MailFrom.Address != "no-reply@authbridge.test" || !cfg.Facebook.UsesOIDC {
		t.Errorf("config %+v", cfg)
	}
	withoutOIDC := validEnvironment()
	withoutOIDC["FACEBOOK_OIDC"] = "false"
	if cfg, err := load(withoutOIDC); err != nil || cfg.Facebook.UsesOIDC {
		t.Errorf("FACEBOOK_OIDC=false: %v, %v", cfg.Facebook.UsesOIDC, err)
	}
	production := validEnvironment()
	maps.Copy(production, map[string]string{"APP_ENV": "production", "PUBLIC_URL": "https://example.com"})
	if cfg, err := load(production); err != nil || !cfg.IsProduction {
		t.Errorf("production: %v", err)
	}
}

func TestLoadProblems(t *testing.T) {
	for name, test := range map[string]struct {
		change map[string]string
		want   string
	}{
		"empty key":            {map[string]string{"CODE_HMAC_KEY": ""}, "CODE_HMAC_KEY is required"},
		"short key":            {map[string]string{"CODE_HMAC_KEY": "c2VjcmV0"}, "CODE_HMAC_KEY must be"},
		"no database":          {map[string]string{"DATABASE_URL": ""}, "DATABASE_URL is required"},
		"unknown environment":  {map[string]string{"APP_ENV": "staging"}, "APP_ENV must be"},
		"no environment":       {map[string]string{"APP_ENV": ""}, "APP_ENV is required"},
		"public url with path": {map[string]string{"PUBLIC_URL": "https://example.com/app"}, "PUBLIC_URL must look"},
		"bad sender":           {map[string]string{"MAIL_FROM": "nobody"}, "MAIL_FROM must look"},
		"half of google":       {map[string]string{"GOOGLE_CLIENT_ID": "id"}, "GOOGLE_CLIENT_SECRET"},
		"half of facebook":     {map[string]string{"FACEBOOK_APP_SECRET": "x"}, "FACEBOOK_APP_ID"},
		"half of telegram":     {map[string]string{"TELEGRAM_CLIENT_ID": "1"}, "TELEGRAM_CLIENT_SECRET"},
		"fake telegram in production": {map[string]string{
			"APP_ENV": "production", "PUBLIC_URL": "https://example.com", "TELEGRAM_ISSUER_URL": "http://localhost:9090/telegram",
		}, "not allowed in production"},
		"unclear switch":     {map[string]string{"FACEBOOK_OIDC": "no"}, "FACEBOOK_OIDC must be"},
		"http in production": {map[string]string{"APP_ENV": "production"}, "https"},
		"fake in production": {map[string]string{
			"APP_ENV": "production", "PUBLIC_URL": "https://example.com", "FACEBOOK_GRAPH_URL": "http://localhost:9090",
		}, "not allowed in production"},
	} {
		environment := validEnvironment()
		maps.Copy(environment, test.change)
		_, err := load(environment)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: %v", name, err)
		} else if strings.Contains(err.Error(), "c2VjcmV0") {
			t.Errorf("%s: the message has the secret", name)
		}
	}
}
