package web

import (
	"archive/zip"
	"bytes"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http/httptest"
	"net/mail"
	"net/url"
	"strings"
	"testing"

	aeszip "github.com/yeka/zip"
)

func TestDraftZIP(t *testing.T) {
	w := httptest.NewRecorder()
	new(Server).handleDraftZIP(w, httptest.NewRequest("GET", "/brouillons/apercu.zip?lang=de", nil))
	if w.Code != 400 || w.Header().Get("Content-Disposition") != "" {
		t.Fatal("invalid language accepted")
	}
	for _, lang := range []string{"fr", "en"} {
		var messages []overviewMessage
		for i, d := range originals {
			d.Lang = lang
			if lang == "en" {
				d.Inquiry = d.English
			}
			d.Body = withSignature(d.Body, lang, "", "Léa & Alex\nÉquipe")
			if i == 0 {
				d.Subject = "Réponse / test"
				d.Body = "Bonjour\n\nFin personnalisée"
			}
			messages = append(messages, overviewMessage{procedureDraft: d})
		}
		pdf := []byte("%PDF-test")
		data, err := draftZIP(messages, pdf, lang, "")
		if err != nil {
			t.Fatal(err)
		}
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		if len(z.File) != 5 {
			t.Fatal("expected 5 files")
		}
		read := func(name string) []byte {
			t.Helper()
			f, err := z.Open(name)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			b, err := io.ReadAll(f)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		if !bytes.Equal(read("eraser-brouillons-"+lang+".pdf"), pdf) {
			t.Fatal("different PDF")
		}
		for _, d := range messages {
			msg, err := mail.ReadMessage(bytes.NewReader(read(d.ID + "-" + lang + ".eml")))
			if err != nil {
				t.Fatal(err)
			}
			h := msg.Header
			subject, err := new(mime.WordDecoder).DecodeHeader(h.Get("Subject"))
			if err != nil || subject != d.Subject || h.Get("To") != d.To || h.Get("X-Unsent") != "1" || h.Get("Content-Language") != lang {
				t.Errorf("headers differ for %s", d.ID)
			}
			body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
			if err != nil || strings.ReplaceAll(string(body), "\r\n", "\n") != d.Body {
				t.Errorf("body differs for %s", d.ID)
			}
		}
	}
}

func TestEncryptedZIPRequiresConfirmation(t *testing.T) {
	for _, pair := range [][2]string{{"", ""}, {"court", "court"}, {"            ", "            "}, {"exemple de phrase", "autre phrase de test"}, {strings.Repeat("x", 257), strings.Repeat("x", 257)}} {
		form := url.Values{"password": {pair[0]}, "confirmation": {pair[1]}}
		r := httptest.NewRequest("POST", "/brouillons/apercu-chiffre.zip", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		new(Server).handleEncryptedZIP(w, r)
		if w.Code != 400 || w.Header().Get("Content-Disposition") != "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("invalid passphrase not rejected")
		}
	}
}

func TestEncryptedZIP(t *testing.T) {
	const password = "Phrase de test éphémère"
	var messages []overviewMessage
	for _, d := range originals {
		d.Lang = "fr"
		messages = append(messages, overviewMessage{procedureDraft: d})
	}
	pdf := []byte("%PDF-test")
	data, err := draftZIP(messages, pdf, "fr", password)
	if err != nil {
		t.Fatal(err)
	}
	for _, pw := range []string{"", "autre phrase de test", password} {
		z, err := aeszip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		if len(z.File) != 5 {
			t.Fatal("expected five encrypted entries")
		}
		for i, f := range z.File {
			if !f.IsEncrypted() || (i < 4 && !strings.HasPrefix(f.Name, "brouillon-")) {
				t.Fatal("unprotected entry or identifying filename")
			}
			if pw != "" {
				f.SetPassword(pw)
			}
			r, err := f.Open()
			if pw != password {
				if err == nil {
					r.Close()
					t.Fatal("opened encrypted file without correct password")
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if i == 4 {
				if !bytes.Equal(b, pdf) {
					t.Fatal("PDF mismatch")
				}
			} else if !bytes.Contains(b, []byte("To: "+messages[i].To+"\r\n")) {
				t.Fatal("recipient mismatch")
			}
		}
	}
}
