// Package followup decides what to do after a GDPR request has gone out:
// deadlines, next steps, answers to common excuses and the final notice.
//
// The workflow is adapted from fuck_data_brokers (MIT),
// https://github.com/gary23w/f-ck_data_brokers.
package followup

import "time"

// Kind is what a reply says. It also becomes the state of the request.
type Kind string

const (
	Sent         Kind = "sent"
	Received     Kind = "received"
	Extended     Kind = "extended"
	WantsID      Kind = "wants_id"
	WantsDetails Kind = "wants_details"
	UseForm      Kind = "use_form"
	ClickLink    Kind = "click_link"
	Refused      Kind = "refused"
	OptedOut     Kind = "opted_out"
	Bounced      Kind = "bounced"
	Done         Kind = "done"
	NoRecord     Kind = "no_record"
	Closed       Kind = "closed"
	Answered     Kind = "answered"
	Unknown      Kind = "unknown"
)

type Choice struct {
	Kind          Kind
	Label, Advice string
}

// Choices lists what the person can record, in the order of the form.
var Choices = []Choice{
	{Received, "Accusé de réception", "Le délai continue de courir. Rien à envoyer pour l’instant."},
	{Extended, "Prolongation annoncée", "Le délai peut être porté à trois mois au total si l’organisme en donne les motifs dans le premier mois."},
	{WantsID, "Pièce d’identité demandée", "Un organisme peut demander des informations supplémentaires s’il a un doute raisonnable sur votre identité. Vous pouvez d’abord demander ce qui motive ce doute et une vérification plus légère."},
	{WantsDetails, "Informations supplémentaires demandées", "Ne communiquez que ce qui est nécessaire pour retrouver vos données."},
	{UseForm, "Renvoi vers un formulaire", "Vous pouvez utiliser le formulaire officiel ou demander le traitement de votre demande écrite."},
	{ClickLink, "Lien de confirmation à ouvrir", "Vérifiez le domaine du lien et de l’expéditeur avant de l’ouvrir. Eraser n’ouvre jamais ce lien."},
	{OptedOut, "Désinscription confirmée, effacement non confirmé", "Une désinscription ne confirme pas l’effacement. La demande reste ouverte."},
	{Refused, "Refus", "Demandez les motifs précis. Après un second refus, Eraser propose un dernier courrier avant plainte."},
	{Bounced, "Message non distribué", "La demande n’est pas arrivée. Cherchez un autre contact sur le site officiel, puis envoyez une nouvelle demande."},
	{Done, "Effacement confirmé", "La demande est close. Conservez la réponse."},
	{NoRecord, "Aucune donnée trouvée", "La demande est close. Conservez la réponse."},
	{Closed, "Abandonner le suivi", "Aucune relance ne sera proposée."},
	{Sent, "Rouvrir, sans réponse utile", "Le suivi reprend au délai initial et les refus notés sont remis à zéro."},
}

func Find(kind Kind) (Choice, bool) {
	for _, c := range Choices {
		if c.Kind == kind {
			return c, true
		}
	}
	return Choice{}, false
}

func (k Kind) Label() string {
	switch k {
	case Sent:
		return "Envoyée, sans réponse"
	case Answered:
		return "Réponse envoyée"
	case Closed:
		return "Suivi abandonné"
	}
	if c, ok := Find(k); ok {
		return c.Label
	}
	return "À classer"
}

// Settled reports whether nothing more is expected from the organisation.
func (k Kind) Settled() bool { return k == Done || k == NoRecord || k == Closed }

// Months adds calendar months and stays on the last day of a shorter month,
// unlike time.AddDate, which would turn 31 January into 3 March.
func Months(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// Deadline follows article 12(3): one month, or three when extended.
func Deadline(sent time.Time, extended bool) time.Time {
	if extended {
		return Months(sent, 3)
	}
	return Months(sent, 1)
}

const (
	AnswerDays = 14 // our own pause after a reminder or an answer
	NoticeDays = 7  // announced in the final notice
)

// Status is the part of a tracked request the rules need.
type Status struct {
	State          Kind
	NextAt         time.Time // when silence becomes worth acting on
	DueAt          time.Time // end of the legal period
	Refusals       int
	Reminded, Last bool // reminder and final notice already sent
}

type Step struct {
	Letter    string // letter to offer, empty when there is none
	Label     string
	Action    bool // the person has something to do now
	Complaint bool // the complaint file is worth offering
}

func Next(s Status, now time.Time) Step {
	late := now.After(s.DueAt)
	switch s.State {
	case Done, NoRecord, Closed:
		return Step{Label: "Demande close"}
	case WantsID, WantsDetails, UseForm:
		return Step{Letter: string(s.State), Label: "Répondre à l’organisme", Action: true, Complaint: late}
	case Refused:
		if s.Last {
			return Step{Label: "Préparer une plainte", Action: true, Complaint: true}
		}
		if s.Refusals > 1 {
			return Step{Letter: LetterFinal, Label: "Envoyer un dernier courrier", Action: true, Complaint: true}
		}
		return Step{Letter: string(Refused), Label: "Demander les motifs", Action: true, Complaint: true}
	case ClickLink:
		return Step{Label: "Vérifier le lien reçu", Action: true, Complaint: late}
	case Bounced:
		return Step{Label: "Trouver un autre contact", Action: true}
	}
	if !now.After(s.NextAt) {
		return Step{Label: "Attendre la réponse", Complaint: late}
	}
	if s.Reminded || s.Last {
		return Step{Label: "Préparer une plainte", Action: true, Complaint: true}
	}
	return Step{Letter: LetterReminder, Label: "Relancer", Action: true, Complaint: late}
}
