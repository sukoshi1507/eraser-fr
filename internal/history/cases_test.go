package history

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/eraser-privacy/eraser/internal/followup"
)

func TestCases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.db")
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	sent := time.Now().AddDate(0, 0, -50)
	add := func(broker, template string, status Status, at time.Time) {
		t.Helper()
		must(s.Add(&Record{BrokerID: broker, BrokerName: broker, Email: "a@example.org", Template: template, Status: status, SentAt: at}))
	}
	add("a", "gdpr", StatusSent, sent)
	add("a", "gdpr", StatusSent, sent.AddDate(0, 0, 5)) // same open case
	add("b", "ccpa", StatusSent, sent)
	add("c", "gdpr", StatusFailed, sent)
	list := func(n int) []Case {
		t.Helper()
		cases, err := s.Cases()
		must(err)
		if len(cases) != n {
			t.Fatalf("%d cases: %+v", len(cases), cases)
		}
		return cases
	}
	list(1)
	c := list(1)[0] // a second read must not attach the requests again
	if !c.SentAt.Equal(sent) || !c.DueAt.Equal(followup.Deadline(sent, false)) {
		t.Fatal(c)
	}
	get := func(id int64) (Case, []CaseEvent) {
		t.Helper()
		c, events, err := s.Case(id)
		must(err)
		return *c, events
	}
	if _, events := get(c.ID); len(events) != 2 {
		t.Fatal(events)
	}
	now := time.Now()
	must(s.ReserveLetter(c, followup.LetterReminder, "b@example.org", now))
	if err := s.ReserveLetter(c, followup.LetterReminder, "b@example.org", now); !errors.Is(err, ErrDraftConflict) {
		t.Fatal("double reservation", err)
	}
	must(s.Close()) // interrupted while sending
	s, err = NewStore(path)
	must(err)
	c, _ = get(c.ID)
	if c.Pending != followup.LetterReminder || c.Email != "b@example.org" {
		t.Fatal(c)
	}
	if err := s.RecordReply(c, followup.Done, "", now); !errors.Is(err, ErrDraftConflict) {
		t.Fatal("reply during delivery", err)
	}
	must(s.FinishLetter(c, false, "", now))
	c, _ = get(c.ID)
	if c.Pending != "" || c.Reminded {
		t.Fatal(c)
	}
	must(s.ReserveLetter(c, followup.LetterReminder, "b@example.org", now))
	c, _ = get(c.ID)
	must(s.FinishLetter(c, true, "texte", now))
	c, _ = get(c.ID)
	if !c.Reminded || c.State != followup.Answered || followup.Next(c.Status, now).Action || !followup.Next(c.Status, now.AddDate(0, 0, 15)).Complaint {
		t.Fatal(c)
	}
	for range 2 {
		must(s.RecordReply(c, followup.Refused, "non", now))
		c, _ = get(c.ID)
	}
	if followup.Next(c.Status, now).Letter != followup.LetterFinal {
		t.Fatal(c)
	}
	must(s.RecordReply(c, followup.Done, "fait", now))
	settled, _ := get(c.ID)
	id, err := s.TrackCase("a", "a", "", now) // a new request after the case closed
	must(err)
	if id == c.ID {
		t.Fatal("closed case reused")
	}
	if again, err := s.TrackCase("a", "a", "", now); err != nil || again != id {
		t.Fatal(again, err)
	}
	if err := s.RecordReply(settled, followup.Sent, "", now); !errors.Is(err, ErrCaseOpen) {
		t.Fatal("two open cases", err)
	}
	// A bounce restarts the period once the request reaches another address.
	c, _ = get(id)
	must(s.RecordReply(c, followup.Bounced, "", now))
	add("a", "gdpr", StatusSent, now.Add(time.Minute))
	list(2)
	if c, _ = get(id); c.State != followup.Sent || !c.SentAt.Equal(now.Add(time.Minute)) {
		t.Fatal(c)
	}
	must(s.RecordReply(c, followup.Extended, "", now))
	if c, _ = get(id); !c.DueAt.Equal(followup.Deadline(c.SentAt, true)) {
		t.Fatal(c)
	}
	if missing, _, err := s.Case(999); missing != nil || err != nil {
		t.Fatal(missing, err)
	}
}
