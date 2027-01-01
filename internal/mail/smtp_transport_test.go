//go:build integration

package mail

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"
)

type smtpStep struct {
	command   string
	reply     string
	dataReply string
}

type smtpResult struct {
	message []byte
	err     error
}

// scriptedSMTP listens only on a fresh loopback port and captures the SMTP DATA.
// It never relays email or depends on a provider.
func scriptedSMTP(t *testing.T, greeting string, steps ...smtpStep) (string, <-chan smtpResult) {
	t.Helper()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	if err := listener.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	result := make(chan smtpResult, 1)
	go func() {
		received, err := func() ([]byte, error) {
			conn, err := listener.AcceptTCP()
			if err != nil {
				return nil, err
			}
			defer conn.Close()
			if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return nil, err
			}
			peer := textproto.NewConn(conn)
			if err := peer.PrintfLine("%s", greeting); err != nil {
				return nil, err
			}
			var received []byte
			for _, step := range steps {
				line, err := peer.ReadLine()
				if err != nil {
					return nil, err
				}
				if !strings.HasPrefix(line, step.command) {
					return nil, fmt.Errorf("SMTP command %q, wanted %q", line, step.command)
				}
				if err := peer.PrintfLine("%s", step.reply); err != nil {
					return nil, err
				}
				if step.dataReply != "" {
					received, err = peer.ReadDotBytes()
					if err != nil {
						return nil, err
					}
					if err := peer.PrintfLine("%s", step.dataReply); err != nil {
						return nil, err
					}
				}
			}
			return received, nil
		}()
		result <- smtpResult{message: received, err: err}
	}()
	return listener.Addr().String(), result
}

func TestSMTPDelivery(t *testing.T) {
	address, result := scriptedSMTP(t, "220 localhost ESMTP",
		smtpStep{command: "EHLO ", reply: "250 localhost"},
		smtpStep{command: "MAIL FROM:<frifim@example.test>", reply: "250 sender accepted"},
		smtpStep{command: "RCPT TO:<user@example.test>", reply: "250 recipient accepted"},
		smtpStep{command: "DATA", reply: "354 send data", dataReply: "250 queued"},
		smtpStep{command: "QUIT", reply: "221 goodbye"},
	)
	client := SMTP{Address: address, From: "frifim@example.test"}
	const body = "A verification message.\n\nhttps://frifim.example.test/signup/verify?token=sample"
	if err := client.Send(context.Background(), "user@example.test", "Verify email", body); err != nil {
		t.Fatal(err)
	}
	capture := <-result
	if capture.err != nil {
		t.Fatal(capture.err)
	}
	message, err := mail.ReadMessage(bytes.NewReader(capture.message))
	if err != nil {
		t.Fatal(err)
	}
	if message.Header.Get("To") != "user@example.test" || message.Header.Get("Subject") != "Verify email" {
		t.Fatal("wrong message headers")
	}
	decoded, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil || strings.TrimSpace(string(decoded)) != body {
		t.Fatalf("received wrong message body: %v", err)
	}
}

func TestSMTPFailures(t *testing.T) {
	hello := smtpStep{command: "EHLO ", reply: "250 localhost"}
	from := smtpStep{command: "MAIL FROM:", reply: "250 accepted"}
	to := smtpStep{command: "RCPT TO:", reply: "250 accepted"}
	for _, tc := range []struct {
		name, greeting, want string
		tls                  bool
		steps                []smtpStep
	}{
		{"greeting", "554 refused", "SMTP greeting failed", false, nil},
		{"sender", "220 localhost", "SMTP rejected sender", false, []smtpStep{hello, {command: "MAIL FROM:", reply: "550 sender rejected"}}},
		{"recipient", "220 localhost", "SMTP rejected recipient", false, []smtpStep{hello, from, {command: "RCPT TO:", reply: "550 recipient rejected"}}},
		{"data command", "220 localhost", "SMTP DATA rejected", false, []smtpStep{hello, from, to, {command: "DATA", reply: "554 refused"}}},
		{"data delivery", "220 localhost", "SMTP delivery rejected", false, []smtpStep{hello, from, to, {command: "DATA", reply: "354 send data", dataReply: "554 message rejected"}}},
		{"TLS upgrade", "220 localhost", "SMTP STARTTLS failed", true, []smtpStep{hello, {command: "STARTTLS", reply: "454 TLS unavailable"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			address, result := scriptedSMTP(t, tc.greeting, tc.steps...)
			client := SMTP{Address: address, From: "frifim@example.test", StartTLS: tc.tls}
			err := client.Send(context.Background(), "user@example.test", "Verification", "Test body")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("SMTP returned %v, want %q", err, tc.want)
			}
			if capture := <-result; capture.err != nil {
				t.Fatal(capture.err)
			}
		})
	}
}

func TestSMTPInputAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		client   SMTP
		to, want string
	}{
		{SMTP{Address: "no-port", From: "frifim@example.test"}, "user@example.test", "invalid SMTP address"},
		{SMTP{Address: "127.0.0.1:1", From: "Bad <frifim@example.test>"}, "user@example.test", "invalid SMTP mailbox"},
		{SMTP{Address: "127.0.0.1:1", From: "frifim@example.test"}, "bad address", "invalid SMTP mailbox"},
		{SMTP{Address: "127.0.0.1:1", From: "frifim@example.test", Username: "user"}, "user@example.test", "SMTP authentication requires TLS"},
	} {
		err := tc.client.Send(context.Background(), tc.to, "Subject", "Body")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("SMTP returned %v, want %q", err, tc.want)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := SMTP{Address: "127.0.0.1:1", From: "frifim@example.test"}
	if err := client.Send(ctx, "user@example.test", "Subject", "Body"); err == nil || !strings.Contains(err.Error(), "connect to SMTP") {
		t.Fatalf("cancelled SMTP delivery: %v", err)
	}
}
