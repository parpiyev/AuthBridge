package messages

import (
	"context"
	"strings"
	"testing"

	"authbridge/backend/internal/infrastructure/mailer"
)

func TestParseLanguage(t *testing.T) {
	for header, want := range map[string]Language{
		"": Uzbek, "uz": Uzbek, "ru": Russian, "en-US,en;q=0.9": English, "RU-ru": Russian,
		"de,ru;q=0.5,en;q=0.7": English, "de": Uzbek, "*": Uzbek, "en;q=0": Uzbek, "en;q=x,ru": Russian, "uz-Latn, ru": Uzbek,
	} {
		if got := ParseLanguage(header); got != want {
			t.Errorf("%q: got %s, want %s", header, got, want)
		}
	}
}

type collector struct{ messages []mailer.Message }

func (c *collector) Send(_ context.Context, message mailer.Message) error {
	c.messages = append(c.messages, message)
	return nil
}

func TestEveryEmailInEveryLanguage(t *testing.T) {
	var sent collector
	sender := NewSender(&sent, "https://example.com")
	ctx := t.Context()
	for _, language := range []Language{Uzbek, Russian, English} {
		for _, err := range []error{
			sender.SendSignupCode(ctx, "a@example.com", language, "123456"),
			sender.SendAccountExists(ctx, "a@example.com", language),
			sender.SendEmailVerificationCode(ctx, "a@example.com", language, "123456"),
			sender.SendEmailBelongsToAccount(ctx, "a@example.com", language),
			sender.SendPasswordReset(ctx, "a@example.com", language, "token-1"),
		} {
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if len(sent.messages) != 15 {
		t.Fatalf("%d emails", len(sent.messages))
	}
	for _, message := range sent.messages {
		if message.Subject == "" || strings.ContainsAny(message.Subject+message.Text, "'`‘’") {
			t.Errorf("subject or apostrophes: %q %s", message.Subject, message.Text)
		}
		hasCode := strings.Contains(message.Text, "123456") && strings.Contains(message.HTML, "123456")
		hasLink := strings.Contains(message.Text, "https://example.com/") && strings.Contains(message.HTML, `href="https://example.com/`)
		if hasCode == hasLink {
			t.Errorf("email without a code or a link: %s", message.Text)
		}
	}
	if last := sent.messages[14]; !strings.Contains(last.Text, "https://example.com/reset-password#token=token-1") ||
		!strings.Contains(last.HTML, `href="https://example.com/reset-password#token=token-1"`) {
		t.Errorf("reset email: %s", last.HTML)
	}
}
