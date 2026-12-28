package web

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	catalog "github.com/eraser-privacy/eraser/data"
	"github.com/eraser-privacy/eraser/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/csrf"
)

//go:embed fr/*.html
var frenchPages embed.FS
var french = template.Must(template.ParseFS(frenchPages, "fr/*.html"))

func (s *Server) renderFrench(w http.ResponseWriter, r *http.Request, page string, data map[string]interface{}) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	data["Token"] = csrf.Token(r)
	data["Configured"] = s.config != nil
	if strings.HasPrefix(page, "setup/") {
		page = "setup.html"
	}
	if err := french.ExecuteTemplate(w, page, data); err != nil {
		http.Error(w, "Impossible de charger la page.", 500)
	}
}

type reference struct {
	Sources      []string
	Alternatives []string
	Conflict     bool
}

// Only annotate existing records. External directories never provide recipients.
func references(path string) map[string]*reference {
	refs := map[string]*reference{}
	f, err := os.Open(path)
	if err != nil {
		return refs
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil || len(rows) < 2 || len(rows[0]) != 9 || rows[0][4] != "ID Eraser" {
		return refs
	}
	for _, row := range rows[1:] {
		id := row[4]
		if id == "" || strings.Contains(id, ",") {
			continue
		}
		if refs[id] == nil {
			refs[id] = &reference{}
		}
		ref := refs[id]
		if row[7] != "" {
			ref.Conflict = true
		}
		if !slices.Contains(ref.Sources, row[0]) {
			ref.Sources = append(ref.Sources, row[0])
		}
		if row[7] != "" {
			u, err := url.Parse(row[6])
			if err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil {
				label := row[0] + " · " + u.String()
				if !slices.Contains(ref.Alternatives, label) {
					ref.Alternatives = append(ref.Alternatives, label)
				}
			}
		}
	}
	return refs
}

func (s *Server) handleFrance(w http.ResponseWriter, r *http.Request) {
	list := s.getBrokersWithStatus("", "", "", "")
	refs := references("tmp/comparaison.csv")
	rank := map[string]int{"eu": 3, "global": 2}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.Region != b.Region {
			return rank[a.Region] > rank[b.Region]
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	// Merge by curated ID only. Similar names can denote distinct local entities.
	regional := map[string]catalog.Entry{}
	var manual []catalog.Entry
	for _, entry := range catalog.Europe {
		if entry.Existing != "" && s.brokerDB.FindByID(entry.Existing) != nil {
			regional[entry.Existing] = entry
		} else {
			manual = append(manual, entry)
		}
	}
	sent, conflicts, matched, unresolved := 0, 0, 0, 0
	for _, b := range list {
		if b.Status == "sent" {
			sent++
		}
		if refs[b.ID] != nil {
			matched++
		}
		if d, ok := catalog.Audit[b.ID]; ok {
			conflicts++
			if d.Status == "À revoir" {
				unresolved++
			}
		}
	}
	// Four fallback contacts cover seven directory entries.
	inquiries := make(map[string]string)
	for _, draft := range originals {
		for _, id := range draft.Sites {
			inquiries[id] = draft.ID
		}
	}
	data := map[string]interface{}{"Inquiries": inquiries, "Manual": manual, "Regional": regional, "Audit": catalog.Audit, "Unresolved": unresolved, "Europe": catalog.Europe, "List": list, "Refs": refs, "Matched": matched, "Conflicts": conflicts, "Sent": sent, "Actions": 0, "Today": time.Now().Format(time.DateOnly)}
	if s.historyStore != nil {
		records, err := s.historyStore.GetRecentRequests(100)
		data["History"] = records
		data["HistoryError"] = err != nil
		// The directory stays usable when follow-ups cannot be read.
		if cases, err := s.historyStore.Cases(); err == nil {
			data["Actions"] = pendingActions(cases, time.Now())
		}
	}
	s.renderFrench(w, r, "index.html", data)
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	b := s.brokerDB.FindByID(chi.URLParam(r, "brokerID"))
	if b == nil {
		http.NotFound(w, r)
		return
	}
	p := config.Profile{FirstName: "[Prénom]", LastName: "[Nom]", Email: "[Votre adresse électronique]"}
	if s.config != nil {
		p = s.config.Profile
	}
	msg, err := s.tmplEngine.Render("gdpr", p, *b)
	if err != nil {
		http.Error(w, "Aperçu indisponible", 500)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}
