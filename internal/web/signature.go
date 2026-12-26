package web

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/eraser-privacy/eraser/internal/history"
)

const frenchPlaceholder = "[Prénom et nom]"
const englishPlaceholder = "[Full name]"

var errSignature = errors.New("La signature doit contenir au maximum 500 caractères, sans marqueur de signature.")

func placeholder(lang string) string {
	if lang == "en" {
		return englishPlaceholder
	}
	return frenchPlaceholder
}

// Only the final signature line or block belongs to the shared signature.
// A manually signed message keeps its own closing.
func signatureSuffix(body, lang, old string) string {
	text := strings.TrimRight(body, " \t\r\n")
	for _, suffix := range []string{placeholder(lang), old} {
		if suffix != "" && (text == suffix || strings.HasSuffix(text, "\n"+suffix)) {
			return suffix
		}
	}
	return ""
}

func withSignature(body, lang, old, value string) string {
	suffix := signatureSuffix(body, lang, old)
	if suffix == "" {
		return body
	}
	if value == "" {
		value = placeholder(lang)
	}
	text := strings.TrimRight(body, " \t\r\n")
	return strings.TrimSuffix(text, suffix) + value + body[len(text):]
}

func (s *Server) saveDraft(d procedureDraft, form url.Values) error {
	if !form.Has("signature") {
		return s.historyStore.SaveInquiry(d.key(), d.Inquiry)
	}
	sig, err := s.historyStore.InquirySignature()
	if err != nil {
		return err
	}
	if form.Get("signatureRevision") != strconv.Itoa(sig.Revision) {
		return history.ErrDraftConflict
	}
	value := strings.TrimSpace(strings.ReplaceAll(form.Get("signature"), "\r\n", "\n"))
	if form.Get("action") == "clearSignature" {
		value = ""
	}
	if utf8.RuneCountInString(value) > 500 || strings.ContainsAny(value, "\x00\r") || strings.Contains(value, frenchPlaceholder) || strings.Contains(value, englishPlaceholder) {
		return errSignature
	}
	d.Body = withSignature(d.Body, d.Lang, sig.Value, value)
	if sig.Value == value {
		return s.historyStore.SaveInquiry(d.key(), d.Inquiry)
	}

	d.State = "draft"
	updates := map[string]history.Inquiry{d.key(): d.Inquiry}
	for _, base := range originals {
		for _, lang := range []string{"fr", "en"} {
			base.Lang = lang
			key := base.key()
			if key == d.key() {
				continue
			}
			other, err := s.historyStore.Inquiry(key)
			if err != nil {
				return err
			}
			if other.State == "sent" || other.State == "sending" {
				continue
			}
			if other.Revision == 0 {
				other = base.Inquiry
				if lang == "en" {
					other = base.English
				}
			}
			signed := withSignature(other.Body, lang, sig.Value, value)
			if signed != other.Body {
				other.Body = signed
				updates[key] = other
			}
		}
	}
	sig.Value = value
	return s.historyStore.SaveSignature(sig, updates)
}
