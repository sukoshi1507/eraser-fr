package web

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yeka/zip"
)

// Build the complete archive from the same snapshot as the PDF before
// starting the download. Filenames use catalog IDs, never edited subjects.
func draftZIP(messages []overviewMessage, pdf []byte, lang, password string) ([]byte, error) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	now := time.Now()
	create := func(name string, method uint16) (io.Writer, error) {
		h := &zip.FileHeader{Name: name, Method: method}
		h.SetModTime(now)
		if password != "" {
			h.SetPassword(password)
			h.SetEncryptionMethod(zip.AES256Encryption)
		}
		return archive.CreateHeader(h)
	}
	for i, m := range messages {
		name := m.ID
		// ZIP entry names remain visible before extraction.
		if password != "" {
			name = fmt.Sprintf("brouillon-%02d", i+1)
		}
		file, err := create(name+"-"+lang+".eml", zip.Deflate)
		if err != nil {
			return nil, err
		}
		if err = writeDraftEML(file, m.procedureDraft); err != nil {
			return nil, err
		}
	}
	file, err := create("eraser-brouillons-"+lang+".pdf", zip.Store)
	if err != nil {
		return nil, err
	}
	if _, err = file.Write(pdf); err != nil {
		return nil, err
	}
	if err = archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *Server) handleDraftZIP(w http.ResponseWriter, r *http.Request) {
	s.downloadDraftZIP(w, r, "")
}

func (s *Server) handleEncryptedZIP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.ParseForm() != nil {
		http.Error(w, "Formulaire invalide.", http.StatusBadRequest)
		return
	}
	password := r.PostForm.Get("password")
	length := utf8.RuneCountInString(password)
	if length < 12 || length > 256 || !utf8.ValidString(password) ||
		strings.TrimSpace(password) == "" || strings.ContainsAny(password, "\x00\r\n") ||
		password != r.PostForm.Get("confirmation") {
		http.Error(w, "Saisissez deux fois le même mot de passe de 12 à 256 caractères.", http.StatusBadRequest)
		return
	}
	s.downloadDraftZIP(w, r, password)
}

func (s *Server) downloadDraftZIP(w http.ResponseWriter, r *http.Request, password string) {
	messages, pdf := s.renderDraftExport(w, r)
	if pdf == nil {
		return
	}
	lang := draftLanguage(r)
	archive, err := draftZIP(messages, pdf, lang, password)
	if err != nil {
		http.Error(w, "Impossible de créer l’archive ZIP.", http.StatusInternalServerError)
		return
	}
	suffix := ""
	if password != "" {
		suffix = "-chiffre"
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="eraser-brouillons-`+lang+suffix+`.zip"`)
	w.Write(archive)
}
