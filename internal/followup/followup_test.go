package followup

import (
	"strings"
	"testing"
	"time"
)

func day(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDeadline(t *testing.T) {
	for _, c := range []struct {
		sent, want string
		extended   bool
	}{{"2026-12-26", "2027-01-26", false}, {"2027-01-31", "2027-02-28", false}, {"2028-01-31", "2028-02-29", false}, {"2026-11-30", "2027-02-28", true}} {
		if got := Deadline(day(c.sent), c.extended); !got.Equal(day(c.want)) {
			t.Errorf("%s: %s", c.sent, got)
		}
	}
}

func TestRead(t *testing.T) {
	for text, want := range map[string]Kind{
		"Bonjour,\nNous avons supprimé vos données de nos fichiers.":                                     Done,
		"Vos données ont été définitivement effacées.":                                                   Done,
		"Nous avons procédé à la suppression de vos données.":                                            Done,
		"Your personal data has been permanently deleted.":                                               Done,
		"Vos données seront supprimées sous 30 jours.":                                                   Unknown,
		"Vos données n'ont pas été supprimées.":                                                          Unknown,
		"Once verified, your data has been deleted from our systems.":                                    Unknown,
		"Nous ne détenons aucune donnée vous concernant.":                                                NoRecord,
		"We do not hold any personal data about you.":                                                    NoRecord,
		"Si nous ne trouvons aucune donnée, nous vous le dirons.":                                        Unknown,
		"Aucune donnée ne sera vendue.":                                                                  Unknown,
		"Merci de nous transmettre une copie de votre carte d’identité.":                                 WantsID,
		"Nous avons supprimé vos données. Merci de joindre votre passeport pour le reste.":               WantsID,
		"Vous n’avez pas besoin de fournir une pièce d’identité. Vos données ont été supprimées.":        Done,
		"Veuillez remplir le formulaire en ligne\nsuivant : https://example.org/a.b":                     UseForm,
		"We do not accept requests via email.":                                                           UseForm,
		"Cliquez sur le lien ci-dessous pour confirmer votre demande.":                                   ClickLink,
		"Merci de préciser votre ancienne adresse électronique.":                                         WantsDetails,
		"Pour toute information complémentaire, consultez notre site. Nous avons bien reçu votre email.": Received,
		"Nous ne pouvons pas donner suite à votre demande.":                                              Refused,
		"We are unable to process your request.":                                                         Refused,
		"Nous devons prolonger le délai de réponse de deux mois.":                                        Extended,
		"Vous avez été désinscrit de nos listes.":                                                        OptedOut,
		"Nous accusons réception de votre demande.":                                                      Received,
		"Votre message n'a pas pu être remis à son destinataire.":                                        Bounced,
		"Bien à vous": Unknown,
		"":            Unknown,
		"Nous avons bien reçu votre demande.\n\nLe lun. 5 janv. 2027 à 10:00, Léa a écrit :\n> vos données ont été supprimées": Received,
		"Thank you for your message.\nOn Mon, 5 Jan 2027 Lea wrote:\nyour data has been deleted":                               Received,
	} {
		if got := Read(text); got.Kind != want {
			t.Errorf("%q: %s (%s), attendu %s", text, got.Kind, got.Quote, want)
		}
	}
}

func TestNext(t *testing.T) {
	now := day("2027-02-01")
	late := Status{State: Sent, DueAt: day("2027-01-26"), NextAt: day("2027-01-27")}
	if s := Next(late, day("2027-01-10")); s.Action || s.Complaint {
		t.Error("too early", s)
	}
	if s := Next(late, now); s.Letter != LetterReminder || !s.Complaint {
		t.Error("reminder", s)
	}
	late.Reminded, late.State = true, Answered
	if s := Next(late, now); s.Letter != "" || !s.Complaint || !s.Action {
		t.Error("complaint", s)
	}
	if s := Next(Status{State: Refused, Refusals: 1}, now); s.Letter != string(Refused) {
		t.Error("first refusal", s)
	}
	if s := Next(Status{State: Refused, Refusals: 2}, now); s.Letter != LetterFinal {
		t.Error("second refusal", s)
	}
	if s := Next(Status{State: Done}, now); s.Action || s.Letter != "" {
		t.Error("closed", s)
	}
}

func TestLetters(t *testing.T) {
	for lang, letters := range bodies {
		if len(letters) != len(letterLabels) {
			t.Error(lang, len(letters))
		}
		for kind := range letters {
			subject, body, err := Write(kind, lang, Letter{Organisation: "Exemple", Name: "Léa Martin", Subject: "RGPD", Sent: day("2026-12-26"), Now: day("2027-02-01"), France: true})
			if err != nil || subject != "Re: RGPD" || !strings.HasSuffix(body, "Léa Martin") || !strings.Contains(body, "Exemple") || strings.Contains(body, "%!") {
				t.Error(lang, kind, err, body)
			}
			if kind == LetterFinal && (!strings.Contains(body, "CNIL") || !strings.Contains(body, map[string]string{"fr": "08/02/2027", "en": "8 February 2027"}[lang])) {
				t.Error(body)
			}
		}
	}
	if _, _, err := Write("autre", "fr", Letter{}); err == nil {
		t.Error("unknown letter accepted")
	}
}
