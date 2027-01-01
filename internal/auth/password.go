package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	passwordMemory        = 19 * 1024 // KiB
	passwordTime          = 2
	passwordThreads       = 1
	minimumPasswordLength = 15
	maximumPasswordBytes  = 1024
)

type passwords struct{ slots chan struct{} }

func validPassword(password string) bool {
	if !utf8.ValidString(password) || len(password) > maximumPasswordBytes || utf8.RuneCountInString(password) < minimumPasswordLength {
		return false
	}
	switch strings.ToLower(password) {
	case "passwordpassword", "123456789012345", "1234567890123456", "qwertyuiopasdfgh", "letmeinletmeinletmein", "iloveyouiloveyou", "frifimfrifimfrifim", "password123456789", "password12345678", "correcthorsebatterystaple":
		return false
	}
	return true
}

func (p passwords) derive(ctx context.Context, password string, salt []byte, memory, iterations uint32, threads uint8) ([]byte, error) {
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return argon2.IDKey([]byte(password), salt, iterations, memory, threads, 32), nil
}

func (p passwords) hash(ctx context.Context, password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest, err := p.derive(ctx, password, salt, passwordMemory, passwordTime, passwordThreads)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", passwordMemory, passwordTime, passwordThreads, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(digest)), nil
}

func (p passwords) verify(ctx context.Context, password, encoded string) (bool, error) {
	if len(password) > maximumPasswordBytes {
		return false, nil
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, fmt.Errorf("invalid password hash format")
	}
	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil || memory < 8*uint32(threads) || memory > 65536 || iterations < 1 || iterations > 4 || threads < 1 || threads > 4 {
		return false, fmt.Errorf("invalid password hash parameters")
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != 16 {
		return false, fmt.Errorf("invalid password salt")
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != 32 {
		return false, fmt.Errorf("invalid password digest")
	}
	got, err := p.derive(ctx, password, salt, memory, iterations, threads)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
