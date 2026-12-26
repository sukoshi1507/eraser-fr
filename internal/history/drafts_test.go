package history

import (
	"path/filepath"
	"testing"
)

func TestLocalDraft(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SaveInquiry("demo", Inquiry{Subject: "Objet", Body: "Texte"}); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d, err := s.Inquiry("demo")
	if err != nil || d.Revision != 1 || d.Body != "Texte" {
		t.Fatal(d, err)
	}
	if s.ReserveInquiry("demo", "demo:en", 0) != ErrDraftConflict || s.ReserveInquiry("demo", "demo:en", 1) != nil || s.ReserveInquiry("demo", "demo:en", 1) != ErrDraftConflict {
		t.Fatal("réservation non exclusive")
	}
	if err := s.SaveInquiry("demo:en", Inquiry{Subject: "Subject", Body: "Text"}); err != nil {
		t.Fatal(err)
	}
	if s.ReserveInquiry("demo:en", "demo", 1) != ErrDraftConflict {
		t.Fatal("seconde langue en cours")
	}
	if s.FinishInquiry("demo", 1, true) != nil || s.SaveInquiry("demo", d) != ErrDraftConflict {
		t.Fatal("version non verrouillée")
	}
	if s.ReserveInquiry("demo:en", "demo", 1) != ErrDraftConflict {
		t.Fatal("double envoi entre langues")
	}
}
