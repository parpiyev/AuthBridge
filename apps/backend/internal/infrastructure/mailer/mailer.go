// Package mailer sends email over SMTP.
package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"

	"authbridge/backend/internal/infrastructure/config"

	"github.com/google/uuid"
)

const (
	sendTimeout     = 20 * time.Second
	implicitTLSPort = "465"
)

type Message struct {
	To, Subject, Text, HTML string
}

type SMTPMailer struct {
	server config.SMTP
	from   mail.Address
	// Codes and reset links must not travel in the clear outside a developer's machine.
	isTLSRequired bool
}

func New(server config.SMTP, from mail.Address, isTLSRequired bool) *SMTPMailer {
	return &SMTPMailer{server: server, from: from, isTLSRequired: isTLSRequired}
}

func (m *SMTPMailer) Send(ctx context.Context, message Message) error {
	content, err := encode(m.from, message, time.Now())
	if err != nil {
		return fmt.Errorf("encode email: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	client, err := m.connect(ctx)
	if err != nil {
		return fmt.Errorf("connect to smtp server: %w", err)
	}
	defer client.Close()

	if err := deliver(client, m.from.Address, message.To, content); err != nil {
		return fmt.Errorf("deliver email: %w", err)
	}
	return nil
}

func (m *SMTPMailer) connect(ctx context.Context) (*smtp.Client, error) {
	address := net.JoinHostPort(m.server.Host, m.server.Port)
	tlsConfig := &tls.Config{ServerName: m.server.Host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	var err error
	isTLS := m.server.Port == implicitTLSPort
	if isTLS {
		conn, err = (&tls.Dialer{Config: tlsConfig}).DialContext(ctx, "tcp", address)
	} else {
		conn, err = (&net.Dialer{}).DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return nil, errors.Join(err, conn.Close())
		}
	}

	client, err := smtp.NewClient(conn, m.server.Host)
	if err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	if hasStartTLS, _ := client.Extension("STARTTLS"); hasStartTLS && !isTLS {
		if err := client.StartTLS(tlsConfig); err != nil {
			return nil, errors.Join(err, client.Close())
		}
		isTLS = true
	}
	if m.isTLSRequired && !isTLS {
		return nil, errors.Join(errors.New("server does not offer TLS"), client.Close())
	}
	if m.server.Username != "" {
		auth := smtp.PlainAuth("", m.server.Username, m.server.Password, m.server.Host)
		if err := client.Auth(auth); err != nil {
			return nil, errors.Join(err, client.Close())
		}
	}
	return client, nil
}

func deliver(client *smtp.Client, from, to string, content []byte) error {
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		// The server's answer usually repeats the address, and addresses do not belong in logs.
		var smtpErr *textproto.Error
		if errors.As(err, &smtpErr) {
			return fmt.Errorf("recipient refused with status %d", smtpErr.Code)
		}
		return errors.New("recipient refused")
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(content); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// encode builds a message with a plain text and an HTML part.
func encode(from mail.Address, message Message, now time.Time) ([]byte, error) {
	to, err := mail.ParseAddress(message.To)
	if err != nil {
		return nil, errors.New("invalid recipient address")
	}
	if strings.ContainsAny(message.Subject, "\r\n") {
		return nil, errors.New("line break in subject")
	}

	var body bytes.Buffer
	parts := multipart.NewWriter(&body)
	for _, part := range []struct{ contentType, content string }{
		{"text/plain; charset=utf-8", message.Text},
		{"text/html; charset=utf-8", message.HTML},
	} {
		partWriter, err := parts.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.contentType},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		encoder := quotedprintable.NewWriter(partWriter)
		if _, err := encoder.Write([]byte(part.content)); err != nil {
			return nil, err
		}
		if err := encoder.Close(); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}

	_, senderDomain, _ := strings.Cut(from.Address, "@")
	var content bytes.Buffer
	for _, header := range [][2]string{
		{"From", from.String()},
		{"To", (&mail.Address{Address: to.Address}).String()},
		{"Subject", mime.QEncoding.Encode("utf-8", message.Subject)},
		{"Date", now.Format(time.RFC1123Z)},
		{"Message-ID", "<" + uuid.NewString() + "@" + senderDomain + ">"},
		{"Auto-Submitted", "auto-generated"},
		{"MIME-Version", "1.0"},
		{"Content-Type", `multipart/alternative; boundary="` + parts.Boundary() + `"`},
	} {
		content.WriteString(header[0] + ": " + header[1] + "\r\n")
	}
	content.WriteString("\r\n")
	content.Write(body.Bytes())
	return content.Bytes(), nil
}
