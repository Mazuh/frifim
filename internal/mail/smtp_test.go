package mail

import (
	"bytes"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

func TestAccountMessage(t *testing.T) {
	const subject = "Crie sua conta Frifim — confirmação"
	const body = "Olá! Confirme seu e-mail.\n\nhttps://frifim.example.test/signup/verify?token=sample"
	encoded, err := encodeMessage("frifim@example.test", "user@example.test", subject, body)
	if err != nil {
		t.Fatal(err)
	}
	message, err := mail.ReadMessage(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := message.Header.Date(); err != nil {
		t.Fatalf("invalid message date: %v", err)
	}
	if id := message.Header.Get("Message-ID"); !strings.HasPrefix(id, "<") || !strings.HasSuffix(id, "@example.test>") {
		t.Fatalf("invalid message ID: %q", id)
	}
	if decoded, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject")); err != nil || decoded != subject {
		t.Fatalf("subject = %q, %v", decoded, err)
	}
	decoded, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil || strings.ReplaceAll(string(decoded), "\r\n", "\n") != body {
		t.Fatalf("message body mismatch: %v", err)
	}
}
