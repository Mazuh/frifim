// Package mail delivers plain-text account messages over SMTP.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"time"
)

type SMTP struct {
	Address, From, Username, Password string
	StartTLS                          bool
}

func (s SMTP) Send(ctx context.Context, to, subject, body string) error {
	host, _, err := net.SplitHostPort(s.Address)
	if err != nil {
		return fmt.Errorf("invalid SMTP address")
	}
	for _, value := range []string{s.From, to} {
		address, err := mail.ParseAddress(value)
		if err != nil || address.Address != value || address.Name != "" {
			return fmt.Errorf("invalid SMTP mailbox")
		}
	}
	if s.Username != "" && !s.StartTLS {
		return fmt.Errorf("SMTP authentication requires TLS")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.Address)
	if err != nil {
		return fmt.Errorf("connect to SMTP: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set SMTP deadline: %w", err)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("SMTP greeting failed")
	}
	defer client.Close()
	if s.StartTLS {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("SMTP STARTTLS failed: %w", err)
		}
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return fmt.Errorf("SMTP authentication failed")
		}
	}
	if err := client.Mail(s.From); err != nil {
		return fmt.Errorf("SMTP rejected sender")
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("SMTP rejected recipient")
	}
	var message bytes.Buffer
	fmt.Fprintf(&message, "From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", s.From, to, mime.QEncoding.Encode("UTF-8", subject))
	encoded := quotedprintable.NewWriter(&message)
	if _, err := encoded.Write([]byte(body)); err != nil {
		return fmt.Errorf("encode email: %w", err)
	}
	if err := encoded.Close(); err != nil {
		return fmt.Errorf("close email encoding: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA rejected")
	}
	if _, err := writer.Write(message.Bytes()); err != nil {
		return fmt.Errorf("SMTP message write failed")
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("SMTP delivery rejected")
	}
	// The message has been accepted even if QUIT fails.
	_ = client.Quit()
	return nil
}
