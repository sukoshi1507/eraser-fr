package web

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/eraser-privacy/eraser/internal/email"
	"github.com/eraser-privacy/eraser/internal/history"
	"github.com/go-chi/chi/v5"
)

//go:embed fr/drafts.json
var draftJSON []byte

type procedureDraft struct {
	ID, Name, To     string
	Sites            []string
	English          history.Inquiry
	Lang, OtherState string
	history.Inquiry
}

// Preserve existing French drafts under their original SQLite keys.
func (d procedureDraft) key() string {
	if d.Lang == "en" {
		return d.ID + ":en"
	}
	return d.ID
}

func (d procedureDraft) alternateKey() string {
	if d.Lang == "en" {
		return d.ID
	}
	return d.ID + ":en"
}

func (d procedureDraft) unsigned() bool {
	return strings.Contains(d.Body, frenchPlaceholder) || strings.Contains(d.Body, englishPlaceholder)
}

var originals = func() []procedureDraft {
	var drafts []procedureDraft
	if err := json.Unmarshal(draftJSON, &drafts); err != nil {
		panic(err)
	}
	return drafts
}()

func draftLanguage(r *http.Request) string {
	switch r.URL.Query().Get("lang") {
	case "", "fr":
		return "fr"
	case "en":
		return "en"
	default:
		return ""
	}
}

func (d *procedureDraft) useVersion(saved history.Inquiry) {
	if saved.Revision != 0 {
		d.Inquiry = saved
	} else if d.Lang == "en" {
		d.Inquiry = d.English
	}
}

func (s *Server) inquiryFrom() string {
	if s.config != nil && s.config.Email.Provider == "smtp" {
		return s.config.Email.From
	}
	return ""
}

func (s *Server) loadDraft(w http.ResponseWriter, r *http.Request) (procedureDraft, bool) {
	id := chi.URLParam(r, "id")
	if id == "" {
		id = originals[0].ID
	}
	for _, d := range originals {
		if d.ID != id {
			continue
		}
		if s.historyStore == nil {
			http.Error(w, "Stockage local indisponible.", 503)
			return procedureDraft{}, false
		}
		d.Lang = draftLanguage(r)
		if d.Lang == "" {
			http.Error(w, "Langue inconnue.", http.StatusBadRequest)
			return procedureDraft{}, false
		}
		other, err := s.historyStore.Inquiry(d.alternateKey())
		if err != nil {
			http.Error(w, "Lecture de l’autre version impossible.", 500)
			return procedureDraft{}, false
		}
		d.OtherState = other.State
		saved, err := s.historyStore.Inquiry(d.key())
		if err != nil {
			http.Error(w, "Lecture du brouillon impossible.", 500)
			return procedureDraft{}, false
		}
		d.useVersion(saved)
		return d, true
	}
	http.NotFound(w, r)
	return procedureDraft{}, false
}

func draftError(w http.ResponseWriter, err error) {
	if errors.Is(err, history.ErrDraftConflict) {
		http.Error(w, "La version a changé. Revenez en arrière et copiez vos modifications avant de recharger la page.", 409)
		return
	}
	http.Error(w, "Écriture locale impossible. Vérifiez le brouillon avant toute nouvelle tentative.", 500)
}

func (s *Server) draftPage(w http.ResponseWriter, r *http.Request, d procedureDraft, review bool) {
	from := s.inquiryFrom()
	sig, err := s.historyStore.InquirySignature()
	if err != nil {
		http.Error(w, "Lecture de la signature impossible.", 500)
		return
	}
	s.renderFrench(w, r, "drafts.html", map[string]interface{}{
		"Signature": sig, "Placeholder": placeholder(d.Lang),
		"SignatureSaved": r.URL.Query().Get("signature") == "1",
		"Personal":       signatureSuffix(d.Body, d.Lang, sig.Value) == "",
		"Drafts":         originals, "Draft": d, "Review": review, "From": from,
		"Saved":       r.URL.Query().Get("saved") == "1" && d.Revision > 0,
		"Unsigned":    d.unsigned(),
		"Language":    map[string]string{"fr": "français", "en": "anglais"}[d.Lang],
		"OtherLocked": d.OtherState == "sent" || d.OtherState == "sending",
	})
}

func (s *Server) handleDraft(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDraft(w, r)
	if !ok {
		return
	}
	if r.Method == http.MethodGet {
		s.draftPage(w, r, d, false)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	if r.ParseForm() != nil {
		http.Error(w, "Formulaire invalide.", 400)
		return
	}
	form := r.PostForm
	if form.Get("revision") != strconv.Itoa(d.Revision) {
		draftError(w, history.ErrDraftConflict)
		return
	}
	d.Subject = strings.TrimSpace(form.Get("subject"))
	d.Body = strings.ReplaceAll(form.Get("body"), "\r\n", "\n")
	if d.Subject == "" || len(d.Subject) > 900 || strings.ContainsAny(d.Subject, "\r\n\x00") || strings.TrimSpace(d.Body) == "" || len(d.Body) > 60000 || strings.ContainsRune(d.Body, 0) {
		http.Error(w, "Vérifiez l’objet et le texte du message.", 400)
		return
	}
	if err := s.saveDraft(d, form); err != nil {
		if errors.Is(err, errSignature) {
			http.Error(w, err.Error(), 400)
			return
		}
		draftError(w, err)
		return
	}
	next := "?lang=" + d.Lang + "&saved=1"
	switch form.Get("action") {
	case "signature", "clearSignature":
		next += "&signature=1"
	case "switch":
		next = "?lang=en"
		if d.Lang == "en" {
			next = "?lang=fr"
		}
	case "overview":
		http.Redirect(w, r, "/brouillons/apercu?lang="+d.Lang, http.StatusSeeOther)
		return
	case "review":
		next = "/relire?lang=" + d.Lang
	}
	http.Redirect(w, r, "/brouillons/"+d.ID+next, http.StatusSeeOther)
}

func (s *Server) handleDraftReview(w http.ResponseWriter, r *http.Request) {
	if d, ok := s.loadDraft(w, r); ok {
		s.draftPage(w, r, d, true)
	}
}

func (s *Server) handleDraftExport(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDraft(w, r)
	if !ok {
		return
	}
	if r.URL.Query().Get("revision") != strconv.Itoa(d.Revision) {
		draftError(w, history.ErrDraftConflict)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "message/rfc822")
	w.Header().Set("Content-Disposition", "attachment; filename="+d.ID+"-"+d.Lang+".eml")
	_ = writeDraftEML(w, d)
}

func writeDraftEML(w io.Writer, d procedureDraft) error {
	_, err := fmt.Fprintf(w, "X-Unsent: 1\r\nContent-Language: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", d.Lang, d.To, mime.QEncoding.Encode("UTF-8", d.Subject))
	if err != nil {
		return err
	}
	enc := quotedprintable.NewWriter(w)
	if _, err = enc.Write([]byte(d.Body)); err != nil {
		return err
	}
	return enc.Close()
}

func (s *Server) handleDraftSend(w http.ResponseWriter, r *http.Request) {
	d, ok := s.loadDraft(w, r)
	if !ok {
		return
	}
	if d.Revision == 0 || d.State != "draft" || d.unsigned() || s.config == nil || s.config.Email.Provider != "smtp" {
		http.Error(w, "Vérifiez la signature, la sauvegarde et la messagerie.", 409)
		return
	}
	cfg := s.config.Email
	if r.PostFormValue("language") != d.Lang || r.PostFormValue("confirm") != "yes" || r.PostFormValue("revision") != strconv.Itoa(d.Revision) || r.PostFormValue("to") != d.To || r.PostFormValue("from") != cfg.From {
		http.Error(w, "Relisez la version actuelle et confirmez les adresses.", 409)
		return
	}
	if !s.rateLimiter.Allow("send") {
		http.Error(w, "Veuillez patienter.", 429)
		return
	}
	sender, err := email.NewSender(cfg)
	if err != nil {
		http.Error(w, "Messagerie indisponible.", 400)
		return
	}
	if err = s.historyStore.ReserveInquiry(d.key(), d.alternateKey(), d.Revision); err != nil {
		draftError(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	result := sender.Send(ctx, email.Message{From: cfg.From, To: d.To, Subject: d.Subject, Body: d.Body})
	if err = s.historyStore.FinishInquiry(d.key(), d.Revision, result.Success); err != nil {
		draftError(w, err)
		return
	}
	http.Redirect(w, r, "/brouillons/"+d.ID+"/relire?lang="+d.Lang, http.StatusSeeOther)
}

type overviewMessage struct {
	procedureDraft
	SignatureLabel string
	NeedsCheck     bool
}

func (s *Server) draftOverview(w http.ResponseWriter, r *http.Request) map[string]interface{} {
	lang := draftLanguage(r)
	if lang == "" {
		http.Error(w, "Langue inconnue.", http.StatusBadRequest)
		return nil
	}
	if s.historyStore == nil {
		http.Error(w, "Stockage local indisponible.", 503)
		return nil
	}
	sig, saved, err := s.historyStore.InquiryOverview()
	if err != nil {
		http.Error(w, "Lecture des brouillons impossible.", 500)
		return nil
	}
	messages := make([]overviewMessage, 0, len(originals))
	missing, personal := 0, 0
	for _, d := range originals {
		d.Lang = lang
		d.useVersion(saved[d.key()])
		d.OtherState = saved[d.alternateKey()].State
		m := overviewMessage{procedureDraft: d, SignatureLabel: "Signature commune"}
		switch {
		case d.unsigned():
			m.SignatureLabel = "Signature à compléter"
			m.NeedsCheck = true
			missing++
		case signatureSuffix(d.Body, lang, sig.Value) == "":
			m.SignatureLabel = "Fin personnalisée à vérifier"
			m.NeedsCheck = true
			personal++
		}
		messages = append(messages, m)
	}
	return map[string]interface{}{
		"Lang": lang, "Messages": messages, "From": s.inquiryFrom(), "Signature": sig.Value,
		"Missing": missing, "Personal": personal,
	}
}

func (s *Server) handleDraftOverview(w http.ResponseWriter, r *http.Request) {
	if data := s.draftOverview(w, r); data != nil {
		s.renderFrench(w, r, "overview.html", data)
	}
}
