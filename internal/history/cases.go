package history

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/eraser-privacy/eraser/internal/followup"
)

// Case follows one GDPR request until the organisation settles it.
type Case struct {
	ID                                 int64
	BrokerID, BrokerName, Email, Route string // Route is "email" or "site"
	SentAt                             time.Time
	followup.Status
	Pending  string // letter reserved before sending, until its result is known
	Revision int
}

type CaseEvent struct {
	At         time.Time
	Kind, Text string
}

// Event kinds, besides the followup.Kind of a reply.
const (
	EventLetter = "letter:"
	EventFailed = "failed:"
	EventReopen = "reopened"
)

const casesSchema = `
CREATE TABLE IF NOT EXISTS cases (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	broker_id TEXT NOT NULL,
	broker_name TEXT NOT NULL,
	email TEXT NOT NULL,
	route TEXT NOT NULL,
	state TEXT NOT NULL DEFAULT 'sent',
	sent_at DATETIME NOT NULL,
	due_at DATETIME NOT NULL,
	next_at DATETIME NOT NULL,
	refusals INTEGER NOT NULL DEFAULT 0,
	reminded INTEGER NOT NULL DEFAULT 0,
	last_notice INTEGER NOT NULL DEFAULT 0,
	pending TEXT NOT NULL DEFAULT '',
	revision INTEGER NOT NULL DEFAULT 1
);
-- At most one open case per organisation, even with two tabs open.
CREATE UNIQUE INDEX IF NOT EXISTS idx_case_open ON cases(broker_id)
	WHERE state NOT IN ('done','no_record','closed');
CREATE TABLE IF NOT EXISTS case_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	case_id INTEGER NOT NULL,
	at DATETIME NOT NULL,
	kind TEXT NOT NULL,
	text TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_case_events ON case_events(case_id);
-- Requests already attached to a case, so each is read only once.
CREATE TABLE IF NOT EXISTS case_requests (request_id INTEGER PRIMARY KEY);
`

const caseColumns = `id,broker_id,broker_name,email,route,state,sent_at,due_at,next_at,refusals,reminded,last_notice,pending,revision`

func scanCase(row interface{ Scan(...any) error }) (Case, error) {
	var c Case
	err := row.Scan(&c.ID, &c.BrokerID, &c.BrokerName, &c.Email, &c.Route, &c.State, &c.SentAt, &c.DueAt, &c.NextAt,
		&c.Refusals, &c.Reminded, &c.Last, &c.Pending, &c.Revision)
	return c, err
}

func addEvent(tx *sql.Tx, id int64, at time.Time, kind, text string) error {
	_, err := tx.Exec("INSERT INTO case_events(case_id,at,kind,text) VALUES(?,?,?,?)", id, at, kind, text)
	return err
}

// openCase returns the open case of an organisation, creating it if needed.
func openCase(tx *sql.Tx, brokerID, name, email, route string, sent time.Time) (id int64, created bool, err error) {
	err = tx.QueryRow("SELECT id FROM cases WHERE broker_id=? AND state NOT IN ('done','no_record','closed')", brokerID).Scan(&id)
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return id, false, err
	}
	due := followup.Deadline(sent, false)
	result, err := tx.Exec("INSERT INTO cases(broker_id,broker_name,email,route,sent_at,due_at,next_at) VALUES(?,?,?,?,?,?,?)",
		brokerID, name, email, route, sent, due, due)
	if err != nil {
		return 0, false, err
	}
	if id, err = result.LastInsertId(); err != nil {
		return 0, false, err
	}
	return id, true, addEvent(tx, id, sent, string(followup.Sent), "")
}

// SyncCases opens a case for every French GDPR request that was sent. Other
// templates rely on other laws and deadlines, so they are left out.
func (s *Store) SyncCases() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to sync cases: %w", err)
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id,broker_id,broker_name,email,sent_at FROM removal_requests
 WHERE status='sent' AND template='gdpr' AND sent_at IS NOT NULL
 AND id NOT IN (SELECT request_id FROM case_requests) ORDER BY sent_at,id`)
	if err != nil {
		return fmt.Errorf("failed to sync cases: %w", err)
	}
	var requests []Record
	for rows.Next() {
		var r Record
		if err = rows.Scan(&r.ID, &r.BrokerID, &r.BrokerName, &r.Email, &r.SentAt); err != nil {
			rows.Close()
			return fmt.Errorf("failed to sync cases: %w", err)
		}
		requests = append(requests, r)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("failed to sync cases: %w", err)
	}
	if len(requests) == 0 {
		return nil
	}
	for _, r := range requests {
		id, created, err := openCase(tx, r.BrokerID, r.BrokerName, r.Email, "email", r.SentAt)
		if err != nil {
			return fmt.Errorf("failed to open case: %w", err)
		}
		if !created {
			if err = resent(tx, id, r); err != nil {
				return fmt.Errorf("failed to update case: %w", err)
			}
		}
		if _, err = tx.Exec("INSERT INTO case_requests VALUES(?)", r.ID); err != nil {
			return fmt.Errorf("failed to sync cases: %w", err)
		}
	}
	return tx.Commit()
}

// A second request keeps the first deadline, unless the first never arrived.
func resent(tx *sql.Tx, id int64, r Record) error {
	if err := addEvent(tx, id, r.SentAt, string(followup.Sent), "Nouvelle demande envoyée à "+r.Email); err != nil {
		return err
	}
	due := followup.Deadline(r.SentAt, false)
	_, err := tx.Exec(`UPDATE cases SET state='sent',email=?,sent_at=?,due_at=?,next_at=?,reminded=0,last_notice=0,refusals=0,revision=revision+1
 WHERE id=? AND state='bounced'`, r.Email, r.SentAt, due, due, id)
	return err
}

// TrackCase records a request made outside Eraser, such as an online form.
func (s *Store) TrackCase(brokerID, name, email string, sent time.Time) (int64, error) {
	if err := s.SyncCases(); err != nil {
		return 0, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to track request: %w", err)
	}
	defer tx.Rollback()
	id, _, err := openCase(tx, brokerID, name, email, "site", sent)
	if err != nil {
		return 0, fmt.Errorf("failed to track request: %w", err)
	}
	return id, tx.Commit()
}

func (s *Store) Cases() ([]Case, error) {
	if err := s.SyncCases(); err != nil {
		return nil, err
	}
	rows, err := s.db.Query("SELECT " + caseColumns + " FROM cases ORDER BY next_at,id")
	if err != nil {
		return nil, fmt.Errorf("failed to query cases: %w", err)
	}
	defer rows.Close()
	var cases []Case
	for rows.Next() {
		c, err := scanCase(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan case: %w", err)
		}
		cases = append(cases, c)
	}
	return cases, rows.Err()
}

// Case returns nil when the case does not exist.
func (s *Store) Case(id int64) (*Case, []CaseEvent, error) {
	c, err := scanCase(s.db.QueryRow("SELECT "+caseColumns+" FROM cases WHERE id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read case: %w", err)
	}
	rows, err := s.db.Query("SELECT at,kind,text FROM case_events WHERE case_id=? ORDER BY id", id)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query case events: %w", err)
	}
	defer rows.Close()
	var events []CaseEvent
	for rows.Next() {
		var e CaseEvent
		if err = rows.Scan(&e.At, &e.Kind, &e.Text); err != nil {
			return nil, nil, fmt.Errorf("failed to scan case event: %w", err)
		}
		events = append(events, e)
	}
	return &c, events, rows.Err()
}

func (s *Store) changeCase(c Case, now time.Time, kind, text, set string, args ...any) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	args = append(args, c.ID, c.Revision, c.Pending)
	if err = changedOne(tx.Exec("UPDATE cases SET revision=revision+1,"+set+" WHERE id=? AND revision=? AND pending=?", args...)); err != nil {
		return err
	}
	if kind != "" {
		if err = addEvent(tx, c.ID, now, kind, text); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ErrCaseOpen means a newer case for the same organisation is already open.
var ErrCaseOpen = errors.New("another case is open")

// RecordReply applies what the person confirmed about a reply.
func (s *Store) RecordReply(c Case, kind followup.Kind, text string, now time.Time) error {
	if c.Pending != "" {
		return ErrDraftConflict
	}
	if c.State.Settled() && !kind.Settled() {
		var n int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM cases WHERE broker_id=? AND id<>? AND state NOT IN ('done','no_record','closed')", c.BrokerID, c.ID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrCaseOpen
		}
	}
	due, next, refusals, reminded, last := c.DueAt, c.NextAt, c.Refusals, c.Reminded, c.Last
	event := string(kind)
	switch kind {
	case followup.Refused:
		refusals++
	case followup.Extended:
		due = followup.Deadline(c.SentAt, true)
		next = due
		reminded = false
	case followup.Sent:
		due = followup.Deadline(c.SentAt, false)
		next, refusals, reminded, last = due, 0, false, false
		event = EventReopen
	}
	return s.changeCase(c, now, event, text, "state=?,due_at=?,next_at=?,refusals=?,reminded=?,last_notice=?",
		kind, due, next, refusals, reminded, last)
}

// ReserveLetter runs before the SMTP connection opens. An interrupted
// delivery stays reserved, so it can never go out twice on its own.
func (s *Store) ReserveLetter(c Case, letter, to string, now time.Time) error {
	if c.Pending != "" || c.State.Settled() {
		return ErrDraftConflict
	}
	return s.changeCase(c, now, "", "", "pending=?,email=?", letter, to)
}

// FinishLetter records the result of the reserved letter.
func (s *Store) FinishLetter(c Case, sent bool, text string, now time.Time) error {
	if c.Pending == "" {
		return ErrDraftConflict
	}
	if !sent {
		return s.changeCase(c, now, EventFailed+c.Pending, "", "pending=''")
	}
	days := followup.AnswerDays
	if c.Pending == followup.LetterFinal {
		days = followup.NoticeDays
	}
	// Give the organisation time to react, never less than the legal period.
	next := now.AddDate(0, 0, days)
	if c.DueAt.After(next) {
		next = c.DueAt
	}
	return s.changeCase(c, now, EventLetter+c.Pending, text, "pending='',state='answered',next_at=?,reminded=?,last_notice=?",
		next, c.Reminded || c.Pending == followup.LetterReminder, c.Last || c.Pending == followup.LetterFinal)
}
