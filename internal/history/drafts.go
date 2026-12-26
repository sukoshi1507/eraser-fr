package history

import (
	"database/sql"
	"errors"
)

type Inquiry struct {
	Subject, Body, State string
	Revision             int
}

// Revision zero denotes the original embedded draft, before local edits.
func (s *Store) Inquiry(id string) (Inquiry, error) {
	var draft Inquiry
	err := s.db.QueryRow("SELECT subject, body, state, revision FROM inquiry_drafts WHERE id=?", id).
		Scan(&draft.Subject, &draft.Body, &draft.State, &draft.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return Inquiry{}, nil
	}
	return draft, err
}

var ErrDraftConflict = errors.New("draft changed")

func changedOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrDraftConflict
	}
	return nil
}

type Signature struct {
	Value    string
	Revision int
}

func (s *Store) InquirySignature() (Signature, error) {
	var sig Signature
	err := s.db.QueryRow("SELECT value,revision FROM inquiry_signature WHERE id=1").Scan(&sig.Value, &sig.Revision)
	return sig, err
}

// All affected drafts are revision-checked in the same transaction. An old
// review tab therefore cannot export or send a newly signed message.
func (s *Store) SaveSignature(sig Signature, drafts map[string]Inquiry) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = changedOne(tx.Exec("UPDATE inquiry_signature SET value=?,revision=revision+1 WHERE id=1 AND revision=?", sig.Value, sig.Revision)); err != nil {
		return err
	}
	for id, d := range drafts {
		if err = saveInquiry(tx, id, d); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type inquiryWriter interface {
	Exec(string, ...any) (sql.Result, error)
}

func (s *Store) SaveInquiry(id string, d Inquiry) error {
	d.State = "draft"
	return saveInquiry(s.db, id, d)
}

func saveInquiry(db inquiryWriter, id string, d Inquiry) error {
	if d.Revision == 0 {
		return changedOne(db.Exec("INSERT INTO inquiry_drafts(id,subject,body,revision) VALUES(?,?,?,1) ON CONFLICT(id) DO NOTHING", id, d.Subject, d.Body))
	}
	return changedOne(db.Exec(`UPDATE inquiry_drafts SET subject=?,body=?,revision=revision+1,state=?
 WHERE id=? AND revision=? AND state IN ('draft','failed')`, d.Subject, d.Body, d.State, id, d.Revision))
}

// Reserve the reviewed revision before opening an SMTP connection. An
// interrupted delivery remains locked so a restart cannot send it again.
func (s *Store) ReserveInquiry(id, alternate string, revision int) error {
	// The two languages share a single delivery, even in concurrent tabs.
	return changedOne(s.db.Exec(`UPDATE inquiry_drafts SET state='sending'
 WHERE id=? AND revision=? AND state='draft'
 AND NOT EXISTS (SELECT 1 FROM inquiry_drafts WHERE id=? AND state IN ('sending','sent'))`, id, revision, alternate))
}

func (s *Store) FinishInquiry(id string, revision int, sent bool) error {
	state := "failed"
	if sent {
		state = "sent"
	}
	return changedOne(s.db.Exec("UPDATE inquiry_drafts SET state=? WHERE id=? AND revision=? AND state='sending'", state, id, revision))
}

// InquiryOverview reads the signature and both languages in one SQLite
// snapshot, including the case where no draft has been edited yet.
func (s *Store) InquiryOverview() (Signature, map[string]Inquiry, error) {
	var sig Signature
	rows, err := s.db.Query(`SELECT s.value,s.revision,COALESCE(d.id,''),COALESCE(d.subject,''),
 COALESCE(d.body,''),COALESCE(d.state,''),COALESCE(d.revision,0)
 FROM inquiry_signature s LEFT JOIN inquiry_drafts d ON 1=1 WHERE s.id=1`)
	if err != nil {
		return sig, nil, err
	}
	defer rows.Close()
	saved := make(map[string]Inquiry)
	for rows.Next() {
		var id string
		var d Inquiry
		if err := rows.Scan(&sig.Value, &sig.Revision, &id, &d.Subject, &d.Body, &d.State, &d.Revision); err != nil {
			return sig, nil, err
		}
		if id != "" {
			saved[id] = d
		}
	}
	return sig, saved, rows.Err()
}
