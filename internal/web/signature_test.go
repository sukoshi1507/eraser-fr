package web

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eraser-privacy/eraser/internal/history"
)

func TestSharedSignature(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	store, err := history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	s := Server{historyStore: store}
	first := originals[0]
	first.Lang = "fr"
	first.Body = "Question personnalisée\n" + first.Body
	form := url.Values{"signature": {"Léa Test\r\nÉquipe A"}, "signatureRevision": {"0"}}
	if err = s.saveDraft(first, form); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s.historyStore = store
	if err = s.saveDraft(first, form); !errors.Is(err, history.ErrDraftConflict) {
		t.Fatal("stale signature accepted", err)
	}
	for _, draft := range originals {
		for _, lang := range []string{"fr", "en"} {
			draft.Lang = lang
			saved, err := store.Inquiry(draft.key())
			if err != nil || saved.Revision != 1 || !strings.HasSuffix(saved.Body, "Léa Test\nÉquipe A") || strings.Contains(saved.Body, placeholder(lang)) {
				t.Fatal(draft.key(), err)
			}
		}
	}
	if err = store.ReserveInquiry("mylife", "mylife:en", 1); err != nil {
		t.Fatal(err)
	}
	if err = store.FinishInquiry("mylife", 1, true); err != nil {
		t.Fatal(err)
	}
	manual, err := store.Inquiry("blue-action:en")
	if err != nil {
		t.Fatal(err)
	}
	manual.Body = "Manually signed\nSomeone else"
	if err = store.SaveInquiry("blue-action:en", manual); err != nil {
		t.Fatal(err)
	}
	first.Inquiry, err = store.Inquiry(first.key())
	if err != nil {
		t.Fatal(err)
	}
	form.Set("signatureRevision", "1")
	form.Set("signature", "New name")
	if err = s.saveDraft(first, form); err != nil {
		t.Fatal(err)
	}
	first.Inquiry, err = store.Inquiry(first.key())
	if err != nil || !strings.HasPrefix(first.Body, "Question personnalisée") || strings.Count(first.Body, "New name") != 1 || strings.Contains(first.Body, "Léa Test") {
		t.Fatal("signature update", err)
	}
	if err = store.ReserveInquiry(first.key(), first.alternateKey(), 1); !errors.Is(err, history.ErrDraftConflict) {
		t.Fatal("old preview accepted")
	}
	form.Set("signatureRevision", "2")
	form.Set("action", "clearSignature")
	if err = s.saveDraft(first, form); err != nil {
		t.Fatal(err)
	}
	for id, ending := range map[string]string{"mylife": "Léa Test\nÉquipe A", "blue-action:en": manual.Body, "nuwber": frenchPlaceholder, "nuwber:en": englishPlaceholder} {
		draft, err := store.Inquiry(id)
		if err != nil || !strings.HasSuffix(draft.Body, ending) {
			t.Fatal(id, err)
		}
	}
}
