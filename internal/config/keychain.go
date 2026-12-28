package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/zalando/go-keyring"
)

// Passwords live in the system keychain: Secret Service on Linux, Keychain on
// macOS, Credential Manager on Windows. Without one, they stay in the config
// file, readable by its owner only.
const keychainService = "eraser"

// The system may ask the person to unlock the keychain, so leave them time.
const keychainTimeout = time.Minute

var errKeychainOff = errors.New("keychain disabled by ERASER_NO_KEYCHAIN")

func withKeychain(use func() (string, error)) (string, error) {
	if os.Getenv("ERASER_NO_KEYCHAIN") != "" {
		return "", errKeychainOff
	}
	type answer struct {
		value string
		err   error
	}
	done := make(chan answer, 1)
	go func() {
		value, err := use()
		done <- answer{value, err}
	}()
	select {
	case a := <-done:
		return a.value, a.err
	case <-time.After(keychainTimeout):
		return "", errors.New("the system keychain did not answer")
	}
}

type secret struct {
	account    string
	password   *string
	inKeychain *bool
}

func (c *Config) secrets() []secret {
	return []secret{
		{"smtp:" + c.Email.SMTP.Username + "@" + c.Email.SMTP.Host, &c.Email.SMTP.Password, &c.Email.SMTP.InKeychain},
		{"imap:" + c.Inbox.Email, &c.Inbox.Password, &c.Inbox.InKeychain},
	}
}

// storeSecrets returns the configuration to write on disk. cfg keeps its
// passwords in memory, and its flags tell where each one was saved.
func storeSecrets(cfg *Config) Config {
	for _, s := range cfg.secrets() {
		if *s.password == "" {
			continue // nothing new: an unreadable keychain entry stays as it is
		}
		_, err := withKeychain(func() (string, error) {
			if err := keyring.Set(keychainService, s.account, *s.password); err != nil {
				return "", err
			}
			// Trust only what can be read back before dropping the file copy.
			saved, err := keyring.Get(keychainService, s.account)
			if err == nil && saved != *s.password {
				err = errors.New("the keychain returned another value")
			}
			return "", err
		})
		*s.inKeychain = err == nil
		if err != nil && !errors.Is(err, errKeychainOff) {
			fmt.Fprintf(os.Stderr, "WARNING: password kept in the config file: %v\n", err)
		}
	}
	disk := *cfg
	for _, s := range disk.secrets() {
		if *s.inKeychain {
			*s.password = ""
		}
	}
	return disk
}

// loadSecrets fills the passwords. One typed by hand in the file comes first.
func loadSecrets(cfg *Config) {
	for _, s := range cfg.secrets() {
		if *s.password != "" || !*s.inKeychain {
			continue
		}
		value, err := withKeychain(func() (string, error) { return keyring.Get(keychainService, s.account) })
		if err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: password unavailable in the system keychain: %v\n", err)
			continue
		}
		*s.password = value
	}
}
