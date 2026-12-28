// Package data embeds the reviewed French directory independently of the
// optional comparison CSV. Manual routes never become SMTP recipients.
package data

import (
	_ "embed"
	"encoding/json"
)

type Entry struct {
	ID, Name, Country, Category, URL, Source, Route, Checked, Label string
	Contact                                                         string // Read on the official page; never a bulk recipient.
	Existing                                                        string // Original broker ID for an overlapping regional record.
	HTTP                                                            int
}

type Check struct{ URL, HTTP, Final, Browser string }

// Review supplements the original HTTP checks. A published contact may
// cover several brands, so it is never used as an automatic recipient.
type Review struct {
	Result, Registry, Contact, Fallback string
	Extra                               []Check
}

type Decision struct {
	Review                               *Review
	Status, Note, URL, Checked, Evidence string
	Checks                               []Check // The first URL is the original Eraser link.
}

//go:embed europe.json
var europeJSON []byte

//go:embed audit.json
var auditJSON []byte

func decode[T any](raw []byte) T {
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		panic(err)
	}
	return value
}

var Europe = decode[[]Entry](europeJSON)
var Audit = decode[map[string]Decision](auditJSON)
