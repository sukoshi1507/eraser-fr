package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	catalog "github.com/eraser-privacy/eraser/data"
	"github.com/eraser-privacy/eraser/internal/broker"
	"github.com/eraser-privacy/eraser/internal/config"
	"github.com/eraser-privacy/eraser/internal/history"
	mail "github.com/eraser-privacy/eraser/internal/template"
)

func TestFrenchJourney(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	engine, err := mail.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	db := &broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "demo", Name: "Exemple", Email: "demo@example.org", Region: "global"}}}
	store, err := history.NewStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server, err := NewServer(8080, nil, path, db, store, engine)
	if err != nil {
		t.Fatal(err)
	}
	router := server.setupRouter()
	cookies := map[string]*http.Cookie{}
	token := ""
	visit := func(path string, form url.Values, status int, contains string) {
		t.Helper()
		method := "GET"
		if form != nil {
			method = "POST"
			form.Set("gorilla.csrf.Token", token)
		}
		req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", "http://localhost:8080")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		for _, c := range w.Result().Cookies() {
			cookies[c.Name] = c
		}
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("%s: %d %.240s", path, w.Code, w.Body.String())
		}
		if m := regexp.MustCompile(`name="csrf" content="([^"]+)"`).FindStringSubmatch(w.Body.String()); m != nil {
			token = strings.ReplaceAll(m[1], "&#43;", "+")
		}
	}
	visit("/setup/profile", url.Values{}, 403, "")
	visit("/brouillons/blue-action", url.Values{}, 403, "")
	visit("/brouillons", nil, 200, "privacy@mtalley.zendesk.com")
	visit("/brouillons/groupe-mississippi", nil, 200, "AdvancedBackgroundChecks.com")
	visit("/brouillons/unknown", nil, 404, "")
	visit("/brouillons?lang=de", nil, 400, "Langue inconnue")
	for _, d := range originals {
		visit("/brouillons/"+d.ID+"?lang=en", nil, 200, d.English.Subject)
		visit("/brouillons/"+d.ID+"/relire?lang=en", nil, 200, "[Full name]")
		visit("/brouillons/"+d.ID+"/export?lang=en&revision=0", nil, 200, "Content-Language: en")
	}
	visit("/brouillons/mylife", nil, 200, "membersupport@mylife.com")
	visit("/brouillons/nuwber", nil, 200, "support@nuwber.com")
	visit("/brouillons/blue-action", url.Values{"revision": {"0"}, "subject": {"x\r\nBcc: other@example.org"}, "body": {"test"}}, 400, "")
	edit := url.Values{"revision": {"0"}, "subject": {"Question privée"}, "body": {"Bonjour\r\n<essai> & texte"}, "action": {"review"}}
	visit("/brouillons/blue-action", edit, 303, "")
	visit("/brouillons/blue-action", edit, 409, "")
	visit("/brouillons/blue-action/relire", nil, 200, "&lt;essai&gt; &amp; texte")
	visit("/brouillons/blue-action/export?revision=1", nil, 200, "X-Unsent: 1")
	visit("/brouillons/blue-action?lang=en", url.Values{"revision": {"0"}, "subject": {"English inquiry"}, "body": {"Hello [Full name]"}, "action": {"switch"}}, 303, "")
	visit("/brouillons/blue-action/relire?lang=en", nil, 200, "Hello [Full name]")
	visit("/brouillons/blue-action?lang=fr", nil, 200, "Question privée")
	visit("/brouillons/blue-action/export?lang=en&revision=1", nil, 200, "Subject: English inquiry")
	visit("/brouillons/blue-action/export?revision=1", nil, 200, "Content-Language: fr")
	visit("/brouillons/blue-action/export?revision=0", nil, 409, "")
	visit("/brouillons/blue-action/envoyer", url.Values{}, 409, "")
	visit("/brouillons/nuwber", url.Values{"revision": {"0"}, "subject": {"Question"}, "body": {"[Prénom et nom]"}}, 303, "")

	visit("/", nil, 200, "Mes démarches RGPD")
	visit("/apercu/demo", nil, 200, "[Prénom]")
	visit("/setup/profile", nil, 200, "Votre identité")
	visit("/setup/profile", url.Values{}, 200, "Prénom obligatoire")
	visit("/setup/profile", url.Values{"first_name": {"Léa"}, "last_name": {"Martin"}, "email": {"lea@example.org"}}, 302, "")
	visit("/setup/email", nil, 200, "Messagerie")
	visit("/setup/email", url.Values{"smtp_username": {"lea@example.org"}, "smtp_password": {"fictif"}, "smtp_host": {"smtp.gmail.com"}, "smtp_port": {"465"}, "smtp_tls": {"on"}}, 302, "")
	visit("/setup/test", nil, 200, "Vérifier l’envoi")
	visit("/setup/complete", url.Values{}, 200, "Configuration terminée")
	cfg, err := config.Load(path)
	if err != nil || cfg.Options.Template != "gdpr" {
		t.Fatalf("config: %v", err)
	}
	visit("/apercu/demo", nil, 200, "Léa Martin")
	visit("/brouillons/blue-action/relire", nil, 200, "Je confirme")
	visit("/brouillons/blue-action/relire?lang=en", nil, 200, "Complétez la signature")
	visit("/brouillons/blue-action?lang=en", url.Values{"revision": {"1"}, "subject": {"English inquiry"}, "body": {"Hello from a test"}, "action": {"review"}}, 303, "")
	visit("/brouillons/blue-action/relire?lang=en", nil, 200, "en anglais à info@blueaction.io")
	if err := store.ReserveInquiry("blue-action", "blue-action:en", 1); err != nil {
		t.Fatal(err)
	}
	visit("/brouillons/blue-action/relire?lang=en", nil, 200, "Un second envoi est bloqué")
	visit("/brouillons/blue-action/envoyer", url.Values{"revision": {"1"}}, 409, "")
	visit("/brouillons/nuwber/envoyer", url.Values{"confirm": {"yes"}, "to": {"support@nuwber.com"}, "revision": {"1"}, "from": {"lea@example.org"}}, 409, "")
	if records, err := store.GetRecentRequests(10); err != nil || len(records) != 0 {
		t.Fatal("unexpected mail history", err)
	}
	cfg.Profile.Phone = "SECRET"
	cfg.Profile.Address = "SECRET"
	msg, err := engine.Render("gdpr", cfg.Profile, db.Brokers[0])
	if err != nil || strings.Contains(msg.Body, "SECRET") || !strings.Contains(msg.Subject, "RGPD") {
		t.Fatal("modèle RGPD")
	}
	for _, status := range []history.Status{history.StatusFailed, history.StatusSent} {
		if err := store.Add(&history.Record{BrokerID: "demo", BrokerName: "Exemple", Template: "gdpr", SentAt: time.Now(), Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	visit("/", nil, 200, `data-status="sent"`)
}

func TestReferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "refs.csv")
	if err := os.WriteFile(path, []byte("a,b,c,d,ID Eraser,f,g,h,i\nTest,,,,demo,,,écart,\nTest,,,,demo,,,,\nAutre,,,,,,,,\n"), 0600); err != nil {
		t.Fatal(err)
	}
	refs := references(path)
	if len(refs) != 1 || !refs["demo"].Conflict || len(refs["demo"].Sources) != 1 {
		t.Fatal(refs)
	}
}

func TestDraftContacts(t *testing.T) {
	seen := map[string]bool{}
	if len(originals) != 4 {
		t.Fatal(len(originals))
	}
	for _, d := range originals {
		if d.Subject == "" || !strings.Contains(d.Body, "[Prénom et nom]") || d.English.Subject == "" || !strings.Contains(d.English.Body, "[Full name]") || !strings.Contains(d.English.Body, "GDPR") {
			t.Fatal(d.ID)
		}
		for _, id := range d.Sites {
			review := catalog.Audit[id].Review
			if review == nil || d.To != review.Contact || seen[id] {
				t.Fatal(id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 7 {
		t.Fatal(seen)
	}
}
