package web

import (
	"os"
	"testing"

	"github.com/zalando/go-keyring"
)

// Tests must never touch the keychain of the person running them.
func TestMain(m *testing.M) {
	keyring.MockInit()
	os.Exit(m.Run())
}
