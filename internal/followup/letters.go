package followup

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"
)

const (
	LetterReminder = "reminder"
	LetterFinal    = "final"
)

// Letter carries only what the first request already gave the organisation.
type Letter struct {
	Organisation, Name, Subject string
	Sent, Now                   time.Time
	France                      bool
}

var letterLabels = map[string]string{
	LetterReminder: "Relance", LetterFinal: "Dernier courrier avant plainte",
	string(WantsID): "Réponse à la demande de pièce d’identité", string(WantsDetails): "Réponse à la demande d’informations",
	string(UseForm): "Réponse au renvoi vers un formulaire", string(Refused): "Demande de motifs après un refus",
}

func LetterLabel(kind string) string { return letterLabels[kind] }

var bodies = map[string]map[string]string{
	"fr": {
		LetterReminder: `Sauf erreur de ma part, je n’ai pas reçu de réponse complète à cette demande.

L’article 12, paragraphe 3, du RGPD prévoit une information sur les mesures prises dans un délai d’un mois à compter de la réception de la demande. Une prolongation doit être annoncée et motivée dans ce même délai.

Merci de me confirmer les mesures prises et leur date, ou de m’indiquer les motifs d’un éventuel refus. Si vous ne détenez aucune donnée me concernant, une simple confirmation me suffit.`,
		string(WantsID): `Vous me demandez un justificatif d’identité. Selon l’article 12, paragraphe 6, du RGPD, des informations supplémentaires peuvent être demandées en cas de doute raisonnable sur l’identité de la personne.

Merci de m’indiquer ce qui motive ce doute et de me proposer un moyen de vérification plus limité, par exemple une confirmation depuis l’adresse électronique concernée.

Mon opposition à la prospection ne donne accès à aucune donnée. Je vous remercie de l’appliquer sans attendre cette vérification.`,
		string(WantsDetails): `Vous me demandez des informations supplémentaires. Merci de rechercher mes données à partir des éléments déjà fournis dans ma demande.

Si cela ne suffit pas, merci de préciser quelle information est strictement nécessaire et pour quelle raison. Si aucune donnée ne correspond, une simple confirmation me suffit.`,
		string(UseForm): `Vous me renvoyez vers un formulaire. Ma demande écrite précise déjà les droits exercés et les éléments permettant de retrouver mes données.

L’article 12, paragraphe 2, du RGPD vous demande de faciliter l’exercice de ces droits. Merci de traiter la demande déjà reçue ou de m’indiquer précisément ce qui vous en empêche.`,
		string(Refused): `Vous n’avez pas donné suite à cette demande. En application de l’article 12, paragraphe 4, du RGPD, merci de m’indiquer les motifs précis de ce refus et les voies de recours.

Si une exception s’applique à certaines données, merci de préciser lesquelles, la base juridique retenue et la durée de conservation.

Je rappelle que l’opposition à la prospection prévue à l’article 21, paragraphes 2 et 3, n’a pas à être motivée. Merci de confirmer que mes données ne sont plus utilisées à cette fin.`,
		LetterFinal: `Malgré mes échanges avec vos services, cette demande n’a toujours pas reçu de suite satisfaisante.

Je souhaite régler ce point directement avec vous. Merci de traiter la demande, ou de m’en indiquer les motifs de refus précis, avant le {{.Limit}}.

Passé cette date, j’envisage de déposer une plainte auprès de {{if .France}}la CNIL{{else}}l’autorité de protection des données compétente{{end}}, en joignant ma demande et nos échanges.`,
	},
	"en": {
		LetterReminder: `I have not received a complete answer to this request.

Article 12(3) of the GDPR requires information on the action taken within one month of receipt of the request. Any extension must be announced and explained within that month.

Please confirm the action taken and its date, or state the reasons for any refusal. If you hold no data about me, a short confirmation is enough.`,
		string(WantsID): `You have asked for proof of identity. Under Article 12(6) of the GDPR, additional information may be requested where there are reasonable doubts about the identity of the person.

Please tell me what gives rise to that doubt and offer a more limited way to verify the request, such as a confirmation from the email address concerned.

My objection to direct marketing gives access to no data. Please apply it without waiting for that verification.`,
		string(WantsDetails): `You have asked for additional information. Please search for my data using the details already given in my request.

If they are not enough, please state which information is strictly necessary and why. If nothing matches, a short confirmation is enough.`,
		string(UseForm): `You have directed me to a form. My written request already states the rights I am exercising and the details needed to find my data.

Article 12(2) of the GDPR requires you to facilitate the exercise of those rights. Please act on the request you have received, or tell me exactly what prevents you from doing so.`,
		string(Refused): `You have not acted on this request. Under Article 12(4) of the GDPR, please state the specific reasons for this refusal and the remedies available.

If an exception applies to some data, please specify which data, the legal basis you rely on and the retention period.

The objection to direct marketing under Article 21(2) and (3) does not need to be justified. Please confirm that my data are no longer used for that purpose.`,
		LetterFinal: `Despite our exchanges, this request has still not been resolved.

I would like to settle this with you directly. Please act on the request, or state the specific reasons for refusing it, by {{.Limit}}.

After that date, I intend to file a complaint with {{if .France}}the CNIL, the French data protection authority,{{else}}the competent data protection authority{{end}} and include my request and our exchanges.`,
	},
}

func Write(kind, lang string, l Letter) (subject, body string, err error) {
	source, ok := bodies[lang][kind]
	if !ok {
		return "", "", fmt.Errorf("unknown letter %s (%s)", kind, lang)
	}
	layout := "02/01/2006"
	opening, about, closing := "À l’attention du service chargé de la protection des données de %s,\n\nMadame, Monsieur,\n\n", "Je reviens vers vous au sujet de la demande d’effacement et d’opposition à la prospection que je vous ai adressée le %s.\n\n", "\n\nCordialement,\n"
	if lang == "en" {
		layout = "2 January 2006"
		opening, about, closing = "To the data protection contact at %s,\n\n", "This concerns the request for erasure and objection to direct marketing that I sent you on %s.\n\n", "\n\nKind regards,\n"
	}
	t, err := template.New(kind).Parse(source)
	if err != nil {
		return "", "", fmt.Errorf("letter template: %w", err)
	}
	var text bytes.Buffer
	err = t.Execute(&text, map[string]any{"France": l.France, "Limit": l.Now.AddDate(0, 0, NoticeDays).Format(layout)})
	if err != nil {
		return "", "", fmt.Errorf("letter template: %w", err)
	}
	name := strings.TrimSpace(l.Name)
	if name == "" {
		name = map[string]string{"fr": "[Prénom et nom]", "en": "[Full name]"}[lang]
	}
	return "Re: " + l.Subject, fmt.Sprintf(opening, l.Organisation) + fmt.Sprintf(about, l.Sent.Format(layout)) + text.String() + closing + name, nil
}
