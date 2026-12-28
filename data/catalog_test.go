package data

import (
	"github.com/eraser-privacy/eraser/internal/broker"
	"github.com/eraser-privacy/eraser/internal/email"
	"net/url"
	"testing"
)

func TestCatalogue(t *testing.T) {
	db, err := broker.LoadFromFile("brokers.yaml")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	links := map[string]bool{}
	checkURL := func(raw string) {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			t.Errorf("URL inattendue %q", raw)
		}
	}
	for _, e := range Europe {
		checkURL(e.URL)
		checkURL(e.Source)
		if seen[e.ID] || links[e.URL] || e.ID == "" || e.Name == "" || len(e.Country) != 2 || e.Checked == "" || (e.HTTP != 200 && e.HTTP != 403) {
			t.Errorf("fiche invalide %s", e.ID)
		}
		if e.Contact != "" && email.ValidateEmail(e.Contact) != nil {
			t.Errorf("contact invalide %s", e.ID)
		}
		seen[e.ID] = true
		links[e.URL] = true
		if e.Existing != "" && db.FindByID(e.Existing) == nil {
			t.Error(e.Existing)
		}
		if db.FindByID(e.ID) != nil {
			t.Errorf("doublon %s", e.ID)
		}
	}
	reviewed := 0
	checked := map[string]bool{}
	for id, d := range Audit {
		b := db.FindByID(id)
		if b == nil || len(d.Checks) < 2 || d.Note == "" {
			t.Fatal(id)
		}
		if d.URL != "" && b.OptOutURL != d.URL {
			t.Errorf("décision non appliquée %s", id)
		}
		if d.Status == "Indisponible" && !b.Disabled {
			t.Error(id)
		}
		if r := d.Review; r != nil {
			reviewed++
			if r.Contact == "" || r.Result == "" || (r.Result == "Non résolu") != (d.Status == "À revoir") || b.OptOutURL != d.URL {
				t.Errorf("seconde vérification incohérente : %s", id)
			}
			checkURL(d.Evidence)
			if r.Fallback != "" {
				checkURL(r.Fallback)
			}
			for _, extra := range r.Extra {
				checkURL(extra.URL)
				if extra.HTTP == "" {
					t.Error(id)
				}
			}
		}
		for _, c := range d.Checks {
			if d.Review != nil && c.Browser == "" {
				t.Error(id)
			}
			checkURL(c.URL)
			checked[c.URL] = true
			if c.HTTP == "" {
				t.Error(id)
			}
		}
	}
	if reviewed != 18 {
		t.Errorf("seconde vérification : %d fiches", reviewed)
	}
	if len(Audit) != 77 || len(checked) != 153 {
		t.Errorf("audit initial incomplet : %d fiches, %d liens", len(Audit), len(checked))
	}
	for _, b := range db.Filter(nil, nil) {
		if b.Disabled {
			t.Fatal("destinataire désactivé", b.ID)
		}
	}
}
