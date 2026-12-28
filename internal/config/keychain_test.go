package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func sample() *Config {
	return &Config{
		Profile: Profile{FirstName: "Léa", LastName: "Martin", Email: "lea@example.org"},
		Email:   EmailConfig{Provider: "smtp", From: "lea@example.org", SMTP: SMTPConfig{Host: "smtp.example.org", Port: 465, Username: "lea", Password: "secret-smtp", UseTLS: true}},
		Inbox:   InboxConfig{Enabled: true, Provider: "gmail", Email: "lea@example.org", Password: "secret-imap"},
	}
}

func saveAndRead(t *testing.T, path string, cfg *Config) string {
	t.Helper()
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Email.SMTP.Password != "secret-smtp" || cfg.Inbox.Password != "secret-imap" {
		t.Fatal("the running configuration lost its passwords")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func load(t *testing.T, path, smtp, imap string) *Config {
	t.Helper()
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Email.SMTP.Password != smtp || cfg.Inbox.Password != imap {
		t.Fatalf("%q %q", cfg.Email.SMTP.Password, cfg.Inbox.Password)
	}
	return cfg
}

func TestKeychain(t *testing.T) {
	t.Setenv("ERASER_NO_KEYCHAIN", "")
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if text := saveAndRead(t, path, sample()); strings.Contains(text, "secret-") {
		t.Fatal("password on disk:\n" + text)
	}
	load(t, path, "secret-smtp", "secret-imap")

	// An unreadable keychain must not lose the reference on the next save.
	keyring.MockInitWithError(errors.New("locked"))
	cfg := load(t, path, "", "")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	if cfg = load(t, path, "", ""); !cfg.Email.SMTP.InKeychain || !cfg.Inbox.InKeychain {
		t.Fatal("reference lost")
	}

	// Without a keychain, the file keeps working as before.
	text := saveAndRead(t, path, sample())
	if !strings.Contains(text, "secret-smtp") || strings.Contains(text, "in_keychain") {
		t.Fatal(text)
	}
	load(t, path, "secret-smtp", "secret-imap")

	// Saving an existing plain-text configuration moves it.
	keyring.MockInit()
	if text = saveAndRead(t, path, load(t, path, "secret-smtp", "secret-imap")); strings.Contains(text, "secret-") {
		t.Fatal(text)
	}

	t.Setenv("ERASER_NO_KEYCHAIN", "1")
	if text = saveAndRead(t, path, sample()); !strings.Contains(text, "secret-imap") {
		t.Fatal(text)
	}
}
