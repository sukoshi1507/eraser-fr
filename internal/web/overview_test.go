package web

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eraser-privacy/eraser/internal/history"
)

func TestDraftOverview(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := Server{historyStore: store}
	view := func(lang string, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		server.handleDraftOverview(w, httptest.NewRequest("GET", "/brouillons/apercu?lang="+lang, nil))
		body := w.Body.String()
		if w.Code != code {
			t.Fatalf("status %d, want %d", w.Code, code)
		}
		if code == 200 {
			if w.Header().Get("Cache-Control") != "no-store" || strings.Contains(body, "/envoyer") || strings.Count(body, "<form") != 1 || !strings.Contains(body, `action="/brouillons/apercu-chiffre.zip?lang=`) || strings.Count(body, "<article") != 4 {
				t.Fatal("expected four read-only messages")
			}
			for _, d := range originals {
				if strings.Count(body, d.To) < 2 {
					t.Errorf("missing recipient %s", d.ID)
				}
			}
		}
		return body
	}
	view("de", 400)
	if strings.Count(view("", 200), frenchPlaceholder) != 4 || strings.Count(view("en", 200), englishPlaceholder) != 4 {
		t.Fatal("wrong language or missing draft")
	}
	if sig, rows, err := store.InquiryOverview(); err != nil || len(rows) != 0 || sig.Revision != 0 {
		t.Fatal("preview changed database", err)
	}
	d := originals[0]
	d.Lang = "fr"
	d.Subject = "Texte <test>"
	d.Body = "Bonjour\nSignature individuelle"
	if err := server.saveDraft(d, url.Values{"signature": {"Léa & Alex"}, "signatureRevision": {"0"}}); err != nil {
		t.Fatal(err)
	}
	fr, en := view("fr", 200), view("en", 200)
	if !strings.Contains(fr, "Texte &lt;test&gt;") || !strings.Contains(fr, d.Body) || !strings.Contains(fr, "Fin personnalisée à vérifier") || strings.Contains(en, d.Body) || strings.Count(fr, "Léa &amp; Alex") != 4 || strings.Count(en, "Léa &amp; Alex") != 5 {
		t.Fatal("custom closing or shared signature mismatch")
	}
}

func TestDraftPDF(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	server := Server{historyStore: store}
	request := func(lang string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		server.handleDraftPDF(w, httptest.NewRequest("GET", "/brouillons/apercu.pdf?lang="+lang, nil))
		return w
	}
	if request("de").Code != 400 {
		t.Fatal("invalid language accepted")
	}
	d := originals[0]
	d.Lang = "fr"
	d.Subject = "Objet <test>"
	if err := server.saveDraft(d, url.Values{"signature": {"Léa & Alex\nÉquipe"}, "signatureRevision": {"0"}}); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"fr", "en"} {
		data := server.draftOverview(httptest.NewRecorder(), httptest.NewRequest("GET", "/brouillons/apercu.pdf?lang="+lang, nil))
		var out strings.Builder
		if err := french.ExecuteTemplate(&out, "overview_pdf.html", data); err != nil {
			t.Fatal(err)
		}
		doc := out.String()
		if strings.Count(doc, "<article>") != 4 || strings.Count(doc, "Léa &amp; Alex\nÉquipe") != 4 || strings.Contains(doc, "Objet &lt;test&gt;") != (lang == "fr") {
			t.Fatal("incorrect PDF content", lang)
		}
		for _, draft := range originals {
			if !strings.Contains(doc, draft.To) {
				t.Fatal("missing recipient", draft.ID)
			}
		}
		// Optional integration check for hosts with an installed browser.
		if os.Getenv("ERASER_TEST_PDF") == "1" {
			w := request(lang)
			if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Disposition"), "eraser-brouillons-"+lang+".pdf") || !strings.HasPrefix(w.Body.String(), "%PDF-") {
				t.Fatal("PDF export failed", lang, w.Code)
			}
		}
	}
}
