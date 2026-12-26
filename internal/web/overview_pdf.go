package web

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Render an escaped, self-contained document in a fresh browser profile.
// No navigation to the application, external resources or mail configuration.
func overviewPDF(parent context.Context, data map[string]interface{}) ([]byte, error) {
	var doc bytes.Buffer
	if err := french.ExecuteTemplate(&doc, "overview_pdf.html", data); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	ctx, closeBrowser := chromedp.NewContext(ctx)
	defer closeBrowser()
	var pdf []byte
	err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		tree, err := page.GetFrameTree().Do(ctx)
		if err != nil {
			return err
		}
		if err = page.SetDocumentContent(tree.Frame.ID, doc.String()).Do(ctx); err != nil {
			return err
		}
		pdf, _, err = page.PrintToPDF().WithPreferCSSPageSize(true).WithPrintBackground(true).Do(ctx)
		return err
	}))
	return pdf, err
}

// Limit concurrent browser processes on the local machine.
var pdfSlot = make(chan struct{}, 1)

func (s *Server) renderDraftExport(w http.ResponseWriter, r *http.Request) ([]overviewMessage, []byte) {
	w.Header().Set("Cache-Control", "no-store")
	data := s.draftOverview(w, r)
	if data == nil {
		return nil, nil
	}
	select {
	case pdfSlot <- struct{}{}:
		defer func() { <-pdfSlot }()
	default:
		http.Error(w, "Un export PDF est déjà en cours. Réessayez dans quelques secondes.", http.StatusTooManyRequests)
		return nil, nil
	}
	pdf, err := overviewPDF(r.Context(), data)
	if err != nil || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		http.Error(w, "Export PDF indisponible. Vérifiez que Chrome ou Chromium est installé et accessible à Eraser.", http.StatusServiceUnavailable)
		return nil, nil
	}
	return data["Messages"].([]overviewMessage), pdf
}

func (s *Server) handleDraftPDF(w http.ResponseWriter, r *http.Request) {
	_, pdf := s.renderDraftExport(w, r)
	if pdf == nil {
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="eraser-brouillons-`+draftLanguage(r)+`.pdf"`)
	w.Write(pdf)
}
