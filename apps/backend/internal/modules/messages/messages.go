// Package messages writes the emails people receive. All their texts are in texts.go.
package messages

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"strings"

	"authbridge/backend/internal/infrastructure/mailer"
)

// Mailer is replaced by a fake in tests.
type Mailer interface {
	Send(ctx context.Context, message mailer.Message) error
}

type Sender struct {
	mailer    Mailer
	publicURL string
}

func NewSender(mailer Mailer, publicURL string) *Sender {
	return &Sender{mailer: mailer, publicURL: publicURL}
}

// The emails have no name in the greeting: anybody can type a name together with someone else's email.

func (s *Sender) SendSignupCode(ctx context.Context, to string, language Language, code string) error {
	return s.send(ctx, to, language, signupCodeTexts[language], code, nil)
}

func (s *Sender) SendAccountExists(ctx context.Context, to string, language Language) error {
	return s.send(ctx, to, language, accountExistsTexts[language], "", s.signInLinks(language))
}

func (s *Sender) SendEmailVerificationCode(ctx context.Context, to string, language Language, code string) error {
	return s.send(ctx, to, language, emailVerificationTexts[language], code, nil)
}

func (s *Sender) SendEmailBelongsToAccount(ctx context.Context, to string, language Language) error {
	return s.send(ctx, to, language, emailBelongsToAccountTexts[language], "", s.signInLinks(language))
}

func (s *Sender) SendPasswordReset(ctx context.Context, to string, language Language, token string) error {
	links := []link{{Label: linkLabels[language].resetPassword, URL: s.publicURL + "/reset-password#token=" + token}}
	return s.send(ctx, to, language, passwordResetTexts[language], "", links)
}

func (s *Sender) signInLinks(language Language) []link {
	return []link{
		{Label: linkLabels[language].signIn, URL: s.publicURL + "/login"},
		{Label: linkLabels[language].forgotPassword, URL: s.publicURL + "/forgot-password"},
	}
}

type link struct{ Label, URL string }

type content struct {
	Language Language
	emailText
	Code  string
	Links []link
}

func (s *Sender) send(ctx context.Context, to string, language Language, text emailText, code string, links []link) error {
	message := content{Language: language, emailText: text, Code: code, Links: links}
	html, err := message.html()
	if err != nil {
		return fmt.Errorf("render email: %w", err)
	}
	return s.mailer.Send(ctx, mailer.Message{To: to, Subject: text.Subject, Text: message.plain(), HTML: html})
}

func (c content) plain() string {
	paragraphs := []string{c.Intro}
	if c.Code != "" {
		paragraphs = append(paragraphs, c.Code)
	}
	for _, link := range c.Links {
		paragraphs = append(paragraphs, link.Label+":\n"+link.URL)
	}
	paragraphs = append(paragraphs, c.Outro)
	return strings.Join(paragraphs, "\n\n") + "\n"
}

var layout = template.Must(template.New("email").Parse(`<!DOCTYPE html>
<html lang="{{.Language}}">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>{{.Subject}}</title></head>
<body style="margin:0;padding:24px;font-family:system-ui,-apple-system,'Segoe UI',Roboto,sans-serif;font-size:16px;line-height:1.5">
<div style="max-width:480px;margin:0 auto">
<p>{{.Intro}}</p>
{{- if .Code}}
<p style="font-size:32px;font-weight:700;letter-spacing:6px">{{.Code}}</p>
{{- end}}
{{- range .Links}}
<p><a href="{{.URL}}">{{.Label}}</a></p>
{{- end}}
<p>{{.Outro}}</p>
<p>AuthBridge</p>
</div>
</body>
</html>
`))

func (c content) html() (string, error) {
	var html bytes.Buffer
	if err := layout.Execute(&html, c); err != nil {
		return "", err
	}
	return html.String(), nil
}
