package web

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	catalog "github.com/eraser-privacy/eraser/data"
	"github.com/eraser-privacy/eraser/internal/broker"
	"github.com/eraser-privacy/eraser/internal/config"
	"github.com/eraser-privacy/eraser/internal/email"
	"github.com/eraser-privacy/eraser/internal/followup"
	"github.com/eraser-privacy/eraser/internal/history"
	"github.com/go-chi/chi/v5"
)

const frenchDate = "02/01/2006"

type caseRow struct {
	history.Case
	Step followup.Step
}

// needsAction also covers a letter whose delivery was interrupted.
func (c caseRow) needsAction() bool { return c.Pending != "" || c.Step.Action }

func caseRows(cases []history.Case, now time.Time) []caseRow {
	rows := make([]caseRow, 0, len(cases))
	for _, c := range cases {
		rows = append(rows, caseRow{c, followup.Next(c.Status, now)})
	}
	rank := func(c caseRow) int {
		switch {
		case c.needsAction():
			return 0
		case c.State.Settled():
			return 2
		}
		return 1
	}
	sort.SliceStable(rows, func(i, j int) bool { return rank(rows[i]) < rank(rows[j]) })
	return rows
}

func pendingActions(cases []history.Case, now time.Time) int {
	n := 0
	for _, c := range caseRows(cases, now) {
		if c.needsAction() {
			n++
		}
	}
	return n
}

func (s *Server) readCases(w http.ResponseWriter) ([]history.Case, bool) {
	if s.historyStore == nil {
		http.Error(w, "Stockage local indisponible.", 503)
		return nil, false
	}
	cases, err := s.historyStore.Cases()
	if err != nil {
		log.Printf("cases: %v", err)
		http.Error(w, "Lecture du suivi impossible.", 500)
		return nil, false
	}
	return cases, true
}

func (s *Server) handleCases(w http.ResponseWriter, r *http.Request) {
	if cases, ok := s.readCases(w); ok {
		now := time.Now()
		s.renderFrench(w, r, "suivi.html", map[string]interface{}{"Cases": caseRows(cases, now), "Actions": pendingActions(cases, now)})
	}
}

// csvText stops a spreadsheet from running a cell as a formula.
func csvText(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

func (s *Server) handleCasesCSV(w http.ResponseWriter, r *http.Request) {
	cases, ok := s.readCases(w)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=eraser-suivi.csv")
	w.Write([]byte("\ufeff")) // Excel needs it to read the accents
	out := csv.NewWriter(w)
	out.Write([]string{"Organisme", "Contact", "Date", "Échéance", "État", "Prochaine étape"})
	for _, c := range caseRows(cases, time.Now()) {
		out.Write([]string{csvText(c.BrokerName), csvText(c.Email), c.SentAt.Format(frenchDate), c.DueAt.Format(frenchDate), c.State.Label(), c.Step.Label})
	}
	out.Flush()
}

func (s *Server) handleCaseTrack(w http.ResponseWriter, r *http.Request) {
	if s.historyStore == nil {
		http.Error(w, "Stockage local indisponible.", 503)
		return
	}
	id := r.PostFormValue("broker")
	name, contact := "", ""
	if b := s.brokerDB.FindByID(id); b != nil {
		name, contact = b.Name, b.Email
	} else {
		for _, entry := range catalog.Europe {
			if entry.ID == id {
				name, contact = entry.Name, entry.Contact
			}
		}
	}
	if name == "" {
		http.NotFound(w, r)
		return
	}
	now := time.Now()
	sent, err := time.ParseInLocation(time.DateOnly, r.PostFormValue("date"), time.Local)
	if err != nil || sent.After(now) || sent.Before(now.AddDate(-5, 0, 0)) {
		http.Error(w, "Vérifiez la date de la démarche.", 400)
		return
	}
	caseID, err := s.historyStore.TrackCase(id, name, contact, sent)
	if err != nil {
		caseError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/suivi/%d", caseID), http.StatusSeeOther)
}

func caseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, history.ErrDraftConflict):
		http.Error(w, "Le suivi a changé entre-temps. Rechargez la page avant de continuer.", 409)
	case errors.Is(err, history.ErrCaseOpen):
		http.Error(w, "Une démarche plus récente est déjà ouverte pour cet organisme.", 409)
	default:
		log.Printf("case: %v", err)
		http.Error(w, "Écriture locale impossible.", 500)
	}
}

func (s *Server) loadCase(w http.ResponseWriter, r *http.Request) (history.Case, []history.CaseEvent, bool) {
	if s.historyStore == nil {
		http.Error(w, "Stockage local indisponible.", 503)
		return history.Case{}, nil, false
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return history.Case{}, nil, false
	}
	c, events, err := s.historyStore.Case(id)
	if err != nil {
		log.Printf("case: %v", err)
		http.Error(w, "Lecture du suivi impossible.", 500)
		return history.Case{}, nil, false
	}
	if c == nil {
		http.NotFound(w, r)
		return history.Case{}, nil, false
	}
	return *c, events, true
}

// postedCase also refuses a form opened before the last change.
func (s *Server) postedCase(w http.ResponseWriter, r *http.Request) (history.Case, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	if r.ParseForm() != nil {
		http.Error(w, "Formulaire invalide.", 400)
		return history.Case{}, false
	}
	c, _, ok := s.loadCase(w, r)
	if ok && r.PostForm.Get("revision") != strconv.Itoa(c.Revision) {
		caseError(w, history.ErrDraftConflict)
		return history.Case{}, false
	}
	return c, ok
}

func eventLabel(kind string) string {
	if letter, ok := strings.CutPrefix(kind, history.EventLetter); ok {
		return "Courrier envoyé : " + followup.LetterLabel(letter)
	}
	if letter, ok := strings.CutPrefix(kind, history.EventFailed); ok {
		return "Envoi non abouti : " + followup.LetterLabel(letter)
	}
	switch followup.Kind(kind) {
	case followup.Sent:
		return "Demande faite"
	case history.EventReopen:
		return "Suivi rouvert"
	case followup.Closed:
		return "Suivi abandonné"
	}
	return "Réponse : " + followup.Kind(kind).Label()
}

type caseEvent struct {
	history.CaseEvent
	Label string
}

// detectedReply finds the last inbox message received since the request.
func (s *Server) detectedReply(c history.Case, events []history.CaseEvent) string {
	since := c.SentAt
	for _, e := range events {
		if e.At.After(since) {
			since = e.At
		}
	}
	responses, err := s.historyStore.GetAllBrokerResponses()
	if err != nil {
		log.Printf("inbox replies: %v", err)
		return ""
	}
	text, last := "", since
	for _, response := range responses {
		if response.BrokerID == c.BrokerID && response.EmailBody != "" && response.ReceivedAt.After(last) {
			text, last = response.EmailBody, response.ReceivedAt
		}
	}
	if runes := []rune(text); len(runes) > 20000 {
		text = string(runes[:20000])
	}
	return text
}

func (s *Server) casePage(w http.ResponseWriter, r *http.Request, c history.Case, events []history.CaseEvent, text string, reading *followup.Reading) {
	detected := false
	if reading == nil {
		text = s.detectedReply(c, events)
		detected = text != ""
	}
	labelled := make([]caseEvent, 0, len(events))
	for _, e := range events {
		labelled = append(labelled, caseEvent{e, eventLabel(e.Kind)})
	}
	advice := ""
	if choice, ok := followup.Find(c.State); ok && c.State != followup.Sent {
		advice = choice.Advice
	}
	s.renderFrench(w, r, "case.html", map[string]interface{}{
		"Case": c, "Step": followup.Next(c.Status, time.Now()), "Events": labelled, "Advice": advice,
		"PendingLabel": followup.LetterLabel(c.Pending), "Choices": followup.Choices,
		"Text": text, "Reading": reading, "Detected": detected,
	})
}

func (s *Server) handleCase(w http.ResponseWriter, r *http.Request) {
	if c, events, ok := s.loadCase(w, r); ok {
		s.casePage(w, r, c, events, "", nil)
	}
}

func (s *Server) handleCaseReply(w http.ResponseWriter, r *http.Request) {
	c, ok := s.postedCase(w, r)
	if !ok {
		return
	}
	text := strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get("text"), "\r\n", "\n"))
	if len(text) > 80000 || strings.ContainsRune(text, 0) {
		http.Error(w, "Le texte de la réponse est trop long.", 400)
		return
	}
	if r.PostForm.Get("action") != "save" {
		_, events, ok := s.loadCase(w, r)
		if ok {
			reading := followup.Read(text)
			s.casePage(w, r, c, events, text, &reading)
		}
		return
	}
	choice, ok := followup.Find(followup.Kind(r.PostForm.Get("kind")))
	if !ok {
		http.Error(w, "Choisissez ce que dit la réponse.", 400)
		return
	}
	if err := s.historyStore.RecordReply(c, choice.Kind, text, time.Now()); err != nil {
		caseError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/suivi/%d", c.ID), http.StatusSeeOther)
}

// inFrance decides whether the last letter names the CNIL.
func inFrance(country string) bool {
	switch strings.ToLower(strings.TrimSpace(country)) {
	case "fr", "fra", "france":
		return true
	}
	return false
}

func (s *Server) handleCaseLetter(w http.ResponseWriter, r *http.Request) {
	lang := draftLanguage(r)
	if lang == "" {
		http.Error(w, "Langue inconnue.", 400)
		return
	}
	if r.Method == http.MethodPost {
		s.postCaseLetter(w, r, lang)
		return
	}
	c, _, ok := s.loadCase(w, r)
	if !ok {
		return
	}
	step := followup.Next(c.Status, time.Now())
	if step.Letter == "" || c.Pending != "" {
		http.Redirect(w, r, fmt.Sprintf("/suivi/%d", c.ID), http.StatusSeeOther)
		return
	}
	var profile config.Profile
	if s.config != nil {
		profile = s.config.Profile
	}
	original, err := s.tmplEngine.Render("gdpr", profile, broker.Broker{Name: c.BrokerName})
	if err != nil {
		http.Error(w, "Courrier indisponible.", 500)
		return
	}
	subject, body, err := followup.Write(step.Letter, lang, followup.Letter{
		Organisation: c.BrokerName, Name: profile.FullName(), Subject: original.Subject,
		Sent: c.SentAt, Now: time.Now(), France: inFrance(profile.Country),
	})
	if err != nil {
		log.Printf("letter: %v", err)
		http.Error(w, "Courrier indisponible.", 500)
		return
	}
	s.renderFrench(w, r, "letter.html", map[string]interface{}{
		"Case": c, "Letter": step.Letter, "Label": followup.LetterLabel(step.Letter), "Lang": lang,
		"Subject": subject, "Body": body, "From": s.inquiryFrom(),
	})
}

func (s *Server) postCaseLetter(w http.ResponseWriter, r *http.Request, lang string) {
	c, ok := s.postedCase(w, r)
	if !ok {
		return
	}
	letter := followup.Next(c.Status, time.Now()).Letter
	if letter == "" || letter != r.PostForm.Get("letter") || c.Pending != "" {
		caseError(w, history.ErrDraftConflict)
		return
	}
	d := procedureDraft{To: strings.TrimSpace(r.PostForm.Get("to")), Lang: lang}
	d.Subject = strings.TrimSpace(r.PostForm.Get("subject"))
	d.Body = strings.ReplaceAll(r.PostForm.Get("body"), "\r\n", "\n")
	if email.ValidateEmail(d.To) != nil || strings.ContainsAny(d.To, "<> \t") {
		http.Error(w, "Vérifiez l’adresse du destinataire.", 400)
		return
	}
	if d.Subject == "" || len(d.Subject) > 900 || strings.ContainsAny(d.Subject, "\r\n\x00") || strings.TrimSpace(d.Body) == "" || len(d.Body) > 60000 || strings.ContainsRune(d.Body, 0) {
		http.Error(w, "Vérifiez l’objet et le texte du courrier.", 400)
		return
	}
	action := r.PostForm.Get("action")
	if action == "export" {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "message/rfc822")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=eraser-suivi-%d-%s.eml", c.ID, lang))
		_ = writeDraftEML(w, d)
		return
	}
	var sender email.Sender
	from := s.inquiryFrom()
	switch action {
	case "mark":
	case "send":
		if d.unsigned() {
			http.Error(w, "Complétez la signature entre crochets avant l’envoi.", 409)
			return
		}
		if from == "" {
			http.Error(w, "Configurez la messagerie avant l’envoi.", 409)
			return
		}
		if !s.rateLimiter.Allow("send") {
			http.Error(w, "Veuillez patienter.", 429)
			return
		}
		var err error
		if sender, err = email.NewSender(s.config.Email); err != nil {
			http.Error(w, "Messagerie indisponible.", 400)
			return
		}
	default:
		http.Error(w, "Action inconnue.", 400)
		return
	}
	if err := s.historyStore.ReserveLetter(c, letter, d.To, time.Now()); err != nil {
		caseError(w, err)
		return
	}
	c.Pending, c.Revision = letter, c.Revision+1
	sent := true
	if sender != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		result := sender.Send(ctx, email.Message{From: from, To: d.To, Subject: d.Subject, Body: d.Body})
		sent = result.Success
	}
	if err := s.historyStore.FinishLetter(c, sent, "À : "+d.To+"\nObjet : "+d.Subject+"\n\n"+d.Body, time.Now()); err != nil {
		caseError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/suivi/%d", c.ID), http.StatusSeeOther)
}

// handleCaseResult settles a delivery interrupted before its result was saved.
func (s *Server) handleCaseResult(w http.ResponseWriter, r *http.Request) {
	c, ok := s.postedCase(w, r)
	if !ok {
		return
	}
	answer := r.PostForm.Get("sent")
	if answer != "yes" && answer != "no" {
		http.Error(w, "Indiquez si le courrier est parti.", 400)
		return
	}
	if err := s.historyStore.FinishLetter(c, answer == "yes", "Envoi confirmé après vérification. Texte à retrouver dans vos messages envoyés.", time.Now()); err != nil {
		caseError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/suivi/%d", c.ID), http.StatusSeeOther)
}

// handleCaseFile gathers the exchanges for a complaint. Nothing is sent.
func (s *Server) handleCaseFile(w http.ResponseWriter, r *http.Request) {
	c, events, ok := s.loadCase(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=eraser-dossier-%d.txt", c.ID))
	fmt.Fprintf(w, "CHRONOLOGIE DE LA DEMANDE RGPD\n\nOrganisme : %s\nContact : %s\nDemande du : %s\nÉchéance estimée : %s\nÉtat : %s\n",
		c.BrokerName, c.Email, c.SentAt.Format(frenchDate), c.DueAt.Format(frenchDate), c.State.Label())
	fmt.Fprint(w, "\nÀ joindre : votre demande initiale (messages envoyés ou copie du formulaire) et les réponses originales.\nCNIL : https://www.cnil.fr/fr/plaintes\n")
	for _, e := range events {
		fmt.Fprintf(w, "\n----------------------------------------\n%s · %s\n", e.At.Format(frenchDate), eventLabel(e.Kind))
		if e.Text != "" {
			fmt.Fprintf(w, "\n%s\n", e.Text)
		}
	}
}
