package mailer

import (
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestEncode(t *testing.T) {
	from := mail.Address{Name: "AuthBridge", Address: "no-reply@authbridge.test"}
	message := Message{To: "ali@example.com", Subject: "Roʻyxatdan oʻtish", Text: "Kod: 123456 oʻ", HTML: "<p>oʻ</p>"}
	content, err := encode(from, message, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mail.ReadMessage(strings.NewReader(string(content)))
	if err != nil {
		t.Fatal(err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(parsed.Header.Get("Subject"))
	if err != nil || subject != message.Subject {
		t.Errorf("subject %q, %v", subject, err)
	}
	_, parameters, err := mime.ParseMediaType(parsed.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(parsed.Body, parameters["boundary"])
	for _, want := range []string{message.Text, message.HTML} {
		part, err := reader.NextRawPart()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(quotedprintable.NewReader(part)); err != nil || string(got) != want {
			t.Errorf("part %q, %v", got, err)
		}
	}
}

func TestEncodeRefusesInjection(t *testing.T) {
	from := mail.Address{Address: "no-reply@authbridge.test"}
	for _, message := range []Message{
		{To: "ali@example.com\r\nBcc: other@example.com", Subject: "x"},
		{To: "ali@example.com", Subject: "x\r\nBcc: other@example.com"},
	} {
		if content, err := encode(from, message, time.Now()); err == nil {
			t.Errorf("accepted: %s", content)
		}
	}
}
