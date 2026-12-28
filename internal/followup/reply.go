package followup

import (
	"regexp"
	"strings"
)

type rule struct {
	kind   Kind
	match  *regexp.Regexp
	unless *regexp.Regexp // the same sentence says the opposite, or only "if"
}

const (
	unneeded = `pas besoin|pas necessaire|inutile de|n'est pas requis|ne (?:nous )?(?:envoyez|transmettez|communiquez) (?:pas|aucun)|not (?:need|require|send)|n't (?:need|require|send)|no need|not (?:required|necessary)|without (?:sending|providing)`
	notYet   = `\b(?:ne|n'[a-z]+|si|lorsque|une fois|apres|avant|sera|seront|serez|allons|not|n't|cannot|unable|if|once|when|after|until|will|would|may|can)\b`
	unsure   = `\b(?:si|lorsque|if|whether|when|unless)\b|confirmer que|encore|still`
)

// Order matters: whatever keeps a request open wins over a success, because
// closing a request by mistake would silence its reminder.
var rules = []rule{
	{Bounced, re(`undeliverable|delivery (?:has )?failed|delivery status notification|address not found|user unknown|mailbox (?:is )?(?:full|unavailable)|non[- ]?(?:distribue|remis)|n'a pas pu etre (?:remis|distribue|delivre)|adresse (?:introuvable|inexistante)|echec de (?:la )?(?:remise|distribution)`), nil},
	{WantsID, re(`piece d'identite|carte (?:nationale )?d'identite|justificatif d'identite|preuve d'identite|passeport|passport|proof of (?:your )?identity|identity document|government[- ]issued|photo id\b|driver'?s licen[cs]e|copy of your id\b`), re(unneeded)},
	{ClickLink, re(`(?:clique[rz]|ouvr(?:ir|ez)|suiv(?:re|ez))[^.!?]{0,60}lien[^.!?]{0,80}(?:confirm|valid|verif)|(?:confirm|valid|verif)[^.!?]{0,80}(?:cliqu|lien)|(?:click|follow|open|use)[^.!?]{0,60}link[^.!?]{0,80}(?:confirm|verif|validat)|(?:confirm|verify|validate)[^.!?]{0,80}(?:click|link)`), nil},
	{UseForm, re(`(?:rempl|complet|utilis|pass|soumet|via|sur|dans)[^.!?]{0,60}(?:formulaire|portail)|(?:complete|fill|use|submit|via|through|visit)[^.!?]{0,60}(?:\bform\b|webform|portal)|(?:do not|cannot|don't) (?:accept|process)[^.!?]{0,40}(?:by|via) e-?mail`), re(`avez (?:bien )?(?:rempli|complete|utilise)|you (?:have )?(?:completed|submitted|used)|` + unneeded)},
	{WantsDetails, re(`(?:informations?|precisions?|elements?|renseignements?) (?:complementaires?|supplementaires?)|(?:merci de|veuillez|pouvez-vous|pourriez-vous)[^.!?]{0,40}(?:preciser|indiquer|communiquer|fournir|transmettre)|(?:additional|more|further) (?:information|details)|(?:please|could you|need you to)[^.!?]{0,40}(?:provide|specify|supply)`), re(`pour (?:toute|plus d|obtenir|en savoir)|si vous (?:souhaitez|desirez|avez)|for (?:more|further|additional|any)|if you|` + unneeded)},
	{Extended, re(`prolong(?:er|ation|e)\b|delai supplementaire|(?:deux|2) mois supplementaires|exten(?:d|ded|sion)[^.!?]{0,60}(?:period|deadline|time|month|days)|(?:additional|further) (?:time|two months|\d+ days)`), re(`ne (?:sera|serons)|will not`)},
	{NoRecord, re(`(?:aucune?|pas (?:de|d')) ?(?:donnees?|information|trace|enregistrement|fiche|compte)|ne (?:detenons|disposons|possedons|traitons)[^.!?]{0,30}(?:aucune?|pas)|(?:vous )?(?:ne figurez|n'etes) pas dans|no (?:matching )?(?:records?|data|information|personal data)\b|(?:do not|don't|not) (?:hold|have|store|process|find|locate)[^.!?]{0,40}(?:data|information|records?)|(?:unable to|could not) (?:find|locate)`), re(unsure + `|ne (?:sera|seront|vendons|vend|partageons)|\bplus\b|vendue|vendons|transmise|partagee|\bsell|\bshare|erreur|manqu|no longer|supprime|efface|deleted|erased`)},
	{Refused, re(`(?:ne pouvons|ne pourrons|ne sommes) pas[^.!?]{0,80}(?:suite|traiter|supprimer|effacer|satisf|en mesure|accepter|tenus)|(?:refus(?:ons|ee|e)|rejet(?:ons|ee|e)|declin(?:ons|ee|e))\b|(?:cannot|can't|unable to|not able to|will not|not obliged to)[^.!?]{0,60}(?:process|fulfil|complete|delete|erase|comply|honou?r)|request (?:has been |is |was )?(?:denied|rejected|declined|refused)|gdpr does not apply|rgpd ne s'applique pas`), re(`si nous|if we|aucune?[^.!?]{0,30}refus`)},
	{Done, re(`(?:avons|a|ont|est|sont) (?:bien |ete |donc |egalement |desormais |definitivement ){0,3}(?:efface|supprime|detruit)(?:e|s|es)?\b|(?:procede|proceder)[^.!?]{0,30}(?:suppression|effacement)|(?:suppression|effacement)[^.!?]{0,60}(?:effectue|realise|termine)|(?:have|has|been|successfully|were|was) (?:now |been |permanently |successfully ){0,3}(?:deleted|erased|removed)|no longer (?:hold|have|store|process)[^.!?]{0,30}(?:data|information)`), re(notYet + `|allons|cours`)},
	{OptedOut, re(`desinscri|desabonn|liste d'(?:opposition|exclusion)|retire[^.!?]{0,30}(?:liste|fichier)|opposition[^.!?]{0,60}(?:prise? en compte|enregistre)|unsubscribed|opted[- ]out|opt[- ]out[^.!?]{0,60}(?:complete|confirmed|processed)|suppression list|do[- ]not[- ]contact`), re(`si vous|pour vous|if you|to (?:unsubscribe|opt)|cliqu|click`)},
	{Received, re(`accus(?:e|ons)[^.!?]{0,20}reception|(?:avons|a) (?:bien )?(?:ete )?recu|bonne reception|pris(?:e)? en (?:compte|charge)|cours de (?:traitement|suppression)|(?:traiterons|reviendrons|repondrons)|(?:have |has been |been )?received your|request (?:has been |was )?received|thank you for (?:contacting|your)|being (?:processed|reviewed)|ticket|numero de dossier`), nil},
}

func re(p string) *regexp.Regexp { return regexp.MustCompile(p) }

var (
	accents = strings.NewReplacer("à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u", "œ", "oe", "’", "'", "‘", "'", "\u00a0", " ", "\u202f", " ",
		"\u0300", "", "\u0301", "", "\u0302", "", "\u0308", "", "\u0327", "")
	// Everything from here on is our own letter, which mentions erasure.
	quoted   = re(`(?im)^\s*(?:le .{4,160}a [ée]crit\s*:|on .{4,160}wrote\s*:|-{2,}\s*(?:message d.origine|original message|forwarded message|message transf).*|(?:de|from)\s*:\s*.+\n\s*(?:envoy[ée]|sent|date|à|to)\s*:)`)
	sentence = re(`[^.!?\n]+(?:\.[a-z0-9][^.!?\n]*)*[.!?]*`)
	space    = re(`[ \t]+`)
	paragraf = re(`\n\s*\n`)
)

// Reading is a suggestion. The person always confirms it.
type Reading struct {
	Kind  Kind
	Quote string // the sentence that led to it
}

// Read looks for the most demanding thing a reply says, in French or English.
func Read(text string) Reading {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if at := quoted.FindStringIndex(text); at != nil {
		text = text[:at[0]]
	}
	var paragraphs []string
	for _, p := range paragraf.Split(text, -1) {
		var lines []string
		for _, line := range strings.Split(p, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), ">") {
				lines = append(lines, strings.TrimSpace(line))
			}
		}
		// Mail programs wrap lines in the middle of a sentence.
		paragraphs = append(paragraphs, strings.Join(lines, " "))
	}
	type part struct{ raw, flat string }
	var parts []part
	for _, raw := range sentence.FindAllString(strings.Join(paragraphs, "\n"), -1) {
		raw = strings.TrimSpace(space.ReplaceAllString(raw, " "))
		if raw != "" {
			parts = append(parts, part{raw, accents.Replace(strings.ToLower(raw))})
		}
	}
	for _, r := range rules {
		for _, p := range parts {
			if r.match.MatchString(p.flat) && (r.unless == nil || !r.unless.MatchString(p.flat)) {
				quote := []rune(p.raw)
				if len(quote) > 300 {
					quote = append(quote[:299], '…')
				}
				return Reading{r.kind, string(quote)}
			}
		}
	}
	return Reading{Kind: Unknown}
}
