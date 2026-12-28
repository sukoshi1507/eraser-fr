package web

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/eraser-privacy/eraser/internal/broker"
	"github.com/eraser-privacy/eraser/internal/config"
	"github.com/eraser-privacy/eraser/internal/followup"
	"github.com/eraser-privacy/eraser/internal/history"
	mail "github.com/eraser-privacy/eraser/internal/template"
)

// fakeSMTP accepts messages on the loopback interface and hands them over.
func fakeSMTP(t *testing.T) (int, chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	messages := make(chan string, 5)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			in := bufio.NewReader(conn)
			fmt.Fprint(conn, "220 test\r\n")
			for {
				line, err := in.ReadString('\n')
				if err != nil {
					break
				}
				switch verb := strings.ToUpper(strings.Fields(line + " x")[0]); verb {
				case "EHLO":
					fmt.Fprint(conn, "250-test\r\n250 AUTH PLAIN\r\n")
				case "AUTH":
					fmt.Fprint(conn, "235 ok\r\n")
				case "DATA":
					fmt.Fprint(conn, "354 go\r\n")
					var data strings.Builder
					for {
						line, err := in.ReadString('\n')
						if err != nil || line == ".\r\n" {
							break
						}
						data.WriteString(line)
					}
					messages <- data.String()
					fmt.Fprint(conn, "250 ok\r\n")
				case "QUIT":
					fmt.Fprint(conn, "221 bye\r\n")
				default:
					fmt.Fprint(conn, "250 ok\r\n")
				}
			}
			conn.Close()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, messages
}

func TestFollowUp(t *testing.T) {
	dir := t.TempDir()
	engine, err := mail.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	store, err := history.NewStore(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db := &broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "demo", Name: "=Exemple", Email: "demo@example.org"}}}
	server, err := NewServer(8080, nil, filepath.Join(dir, "config.yaml"), db, store, engine)
	if err != nil {
		t.Fatal(err)
	}
	router := server.setupRouter()
	cookies, token := map[string]*http.Cookie{}, ""
	visit := func(path string, form url.Values, status int, contains string) string {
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
		body, _ := io.ReadAll(w.Body)
		if w.Code != status || !strings.Contains(string(body), contains) {
			t.Fatalf("%s: %d %.400s", path, w.Code, body)
		}
		if m := regexp.MustCompile(`name="csrf" content="([^"]+)"`).FindStringSubmatch(string(body)); m != nil {
			token = strings.ReplaceAll(m[1], "&#43;", "+")
		}
		return string(body)
	}
	visit("/suivi", url.Values{}, 403, "")
	visit("/suivi", nil, 200, "Aucune démarche suivie")
	sent := time.Now().AddDate(0, 0, -40)
	if err := store.Add(&history.Record{BrokerID: "demo", BrokerName: "=Exemple", Email: "demo@example.org", Template: "gdpr", Status: history.StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	visit("/suivi", nil, 200, "Relancer")
	visit("/", nil, 200, "1 démarche à traiter")
	visit("/suivi.csv", nil, 200, "'=Exemple")
	visit("/suivi/99", nil, 404, "")
	visit("/suivi/abc", nil, 404, "")
	visit("/suivi/1", nil, 200, "Préparer le courrier")
	visit("/suivi/1/courrier", nil, 200, "[Prénom et nom]")
	visit("/suivi/1/courrier?lang=en", nil, 200, "Article 12(3)")

	letter := func(action, revision string) url.Values {
		return url.Values{"action": {action}, "revision": {revision}, "letter": {"reminder"}, "to": {"demo@example.org"}, "subject": {"Re: Démarche"}, "body": {"Bonjour\r\nLéa Martin"}}
	}
	visit("/suivi/1/courrier", letter("send", "1"), 409, "Configurez la messagerie")
	visit("/suivi/1/courrier", letter("export", "1"), 200, "X-Unsent: 1")
	bad := letter("send", "1")
	bad.Set("to", "a@example.org\r\nBcc: b@example.org")
	visit("/suivi/1/courrier", bad, 400, "destinataire")
	bad = letter("send", "1")
	bad.Set("letter", "final")
	visit("/suivi/1/courrier", bad, 409, "")

	port, messages := fakeSMTP(t)
	server.config = &config.Config{
		Profile: config.Profile{FirstName: "Léa", LastName: "Martin", Email: "lea@example.org", Country: "France"},
		Email:   config.EmailConfig{Provider: "smtp", From: "lea@example.org", SMTP: config.SMTPConfig{Host: "127.0.0.1", Port: port, Username: "lea", Password: "fictif"}},
	}
	// A password without TLS is refused: the letter stays to be sent.
	visit("/suivi/1/courrier", letter("send", "1"), 303, "")
	visit("/suivi/1", nil, 200, "Envoi non abouti : Relance")
	server.config.Email.SMTP.Username = ""
	visit("/suivi/1/courrier", letter("send", "3"), 303, "")
	select {
	case m := <-messages:
		if !strings.Contains(m, "To: demo@example.org") {
			t.Fatal(m)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no message")
	}
	visit("/suivi/1/courrier", letter("send", "3"), 409, "") // same form sent twice
	if len(messages) != 0 {
		t.Fatal("sent twice")
	}
	visit("/suivi/1", nil, 200, "Courrier envoyé : Relance")
	visit("/suivi/1/courrier", nil, 303, "") // nothing to send while waiting

	refusal := url.Values{"revision": {"5"}, "text": {"Nous ne pouvons pas donner suite à votre demande. <b>"}, "action": {"read"}}
	page := visit("/suivi/1/reponse", refusal, 200, `value="refused" selected`)
	if strings.Contains(page, "<b>\n") || !strings.Contains(page, "&lt;b&gt;") {
		t.Fatal("reply not escaped")
	}
	refusal.Set("action", "save")
	visit("/suivi/1/reponse", refusal, 400, "") // the person must choose
	refusal.Set("kind", "refused")
	visit("/suivi/1/reponse", refusal, 303, "")
	visit("/suivi/1/reponse", refusal, 409, "")
	refusal.Set("revision", "6")
	visit("/suivi/1/reponse", refusal, 303, "")
	visit("/suivi/1/courrier", nil, 200, "auprès de la CNIL")
	visit("/suivi/1/dossier.txt", nil, 200, "Courrier envoyé : Relance")

	// An interrupted delivery waits for the person and blocks another one.
	c, _, err := store.Case(1)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.ReserveLetter(*c, followup.LetterFinal, c.Email, time.Now()); err != nil {
		t.Fatal(err)
	}
	visit("/suivi/1", nil, 200, "Vérifier l’envoi")
	visit("/suivi/1/courrier", nil, 303, "")
	visit("/suivi/1/resultat", url.Values{"revision": {"8"}}, 400, "")
	visit("/suivi/1/resultat", url.Values{"revision": {"8"}, "sent": {"no"}}, 303, "")
	visit("/suivi/1/reponse", url.Values{"revision": {"9"}, "action": {"save"}, "kind": {"done"}}, 303, "")
	visit("/suivi/1", nil, 200, "Demande close")

	// Procedures completed on another site, including the manual directory.
	today := time.Now().Format(time.DateOnly)
	visit("/suivi", url.Values{"broker": {"unknown"}, "date": {today}}, 404, "")
	visit("/suivi", url.Values{"broker": {"fr-criteo"}, "date": {time.Now().AddDate(0, 0, 2).Format(time.DateOnly)}}, 400, "")
	visit("/suivi", url.Values{"broker": {"fr-criteo"}, "date": {today}}, 303, "")
	visit("/suivi/2", nil, 200, "Démarche en ligne")

	// A reply found by the inbox reader is offered, never applied.
	if err := store.AddBrokerResponse(&history.BrokerResponse{BrokerID: "fr-criteo", BrokerName: "Criteo", ResponseType: "unknown", EmailBody: "Vos données ont été supprimées.", ReceivedAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	visit("/suivi/2", nil, 200, "Une réponse a été trouvée")
	if c, _, err := store.Case(2); err != nil || c.State != followup.Sent {
		t.Fatal(c, err)
	}
}
