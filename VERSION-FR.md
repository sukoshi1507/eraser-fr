# Eraser en français

Depuis la racine du dépôt, lancer `./eraser serve` puis ouvrir [l’annuaire](http://localhost:8080/). Le serveur écoute sur la boucle locale. Pour reconstruire et tester avec Go installé via mise, utiliser les commandes suivantes.

```sh
mise exec go@1.27.5 -- go test ./...
mise exec go@1.27.5 -- go build -o eraser ./cmd/eraser
```

## Préparer une demande

Les filtres **France** et **Europe (France incluse)** affichent les fiches par marché. Les démarches manuelles ont un bouton **Consulter**. Une fiche indique la catégorie, le site, le type de démarche, la date du contrôle, la réponse HTTP et une source distincte lorsqu’elle existe. Les pages françaises de [PagesBlanches](https://assistance.pagesjaunes.fr/hc/fr/articles/360017929780-Je-suis-un-particulier-et-je-souhaite-effacer-l-ensemble-de-mes-donn%C3%A9es-sur-PagesBlanches) et de [Criteo](https://www.criteo.com/fr/privacy/your-rights/) sont aussi accessibles depuis l’accueil.

Les filtres **Liens audités**, **Seconde vérification**, **Liens remplacés** et **À revoir** donnent accès aux décisions. Ouvrir **Aperçu**, puis **Voir les liens et les résultats HTTP** pour consulter les adresses comparées. Lire les [annotations de l’annuaire et de l’audit](ANNOTATIONS.md) pour connaître les limites du contrôle.

Pour les autres organismes, vérifier la procédure et l’adresse auprès de l’organisme. Le classement géographique ne détermine pas l’application du RGPD. Le texte français cible l’opposition à la prospection et l’effacement des données utilisées à cette fin. Consulter [les articles 12, 17, 19 et 21 du RGPD sur le site de la CNIL](https://cnil.fr/fr/reglement-europeen-protection-donnees/chapitre3). Pour adapter la demande à un autre motif, copier le texte et le modifier dans sa messagerie.

Sans profil, l’aperçu utilise des champs à remplacer. La configuration Gmail est facultative. Le mot de passe d’application est rangé dans le trousseau du système (Secret Service sous Linux, Trousseau sous macOS, Gestionnaire d’identification sous Windows). S’il est indisponible, le mot de passe reste en clair dans `~/.eraser/config.yaml`, lisible par votre seul compte sous Linux et macOS. La commande `./eraser trousseau` déplace un mot de passe existant et indique où il se trouve. Pour ne pas utiliser le trousseau, définir `ERASER_NO_KEYCHAIN=1`. Changer d’adresse ne supprime pas l’ancienne entrée « eraser » du trousseau. L’historique retrace les tentatives SMTP, pas les démarches externes. Le bouton d’envoi de l’interface française demande confirmation pour un seul destinataire. La commande `send` et l’interface classique en anglais conservent leurs fonctions d’envoi groupé. Pour simuler en ligne de commande, utiliser `./eraser send --dry-run`.

## Suivre les réponses et relancer

La page [Suivi](http://localhost:8080/suivi) concerne les demandes envoyées avec le modèle RGPD et les démarches externes notées à la main. Les demandes CCPA et génériques n’y figurent pas, car elles relèvent d’autres délais. Un seul suivi reste ouvert par organisme. Une seconde demande ne prolonge pas l’échéance, sauf si la première n’a pas été distribuée.

Eraser calcule l’échéance depuis la date d’envoi, faute de connaître la date de réception. Après une relance ou une réponse, il attend 14 jours avant de proposer la suite, et 7 jours après le dernier courrier. Ces deux durées sont des choix pratiques, pas des délais légaux.

La lecture d’une réponse repose sur des formules courantes et peut se tromper. Elle est donc toujours soumise à votre confirmation. Une désinscription ne clôt pas la demande d’effacement. Eraser n’ouvre aucun lien de confirmation. Si la lecture de la boîte de réception est active, la dernière réponse trouvée est proposée dans la fiche.

Un envoi interrompu bloque les courriers suivants jusqu’à votre vérification dans les messages envoyés. **Je l’ai envoyé moi-même** note un courrier parti depuis une autre messagerie. Les réponses collées et les courriers sont conservés en clair dans la base SQLite locale. **Exporter en CSV** produit un tableau sans le contenu des échanges.

## Comparer les sources

Le rapport facultatif `tmp/comparaison.csv` est relu à chaque ouverture de l’annuaire. Les rapprochements se font par hôte ou par nom normalisé. Les correspondances ambiguës sont laissées de côté dans l’interface. Cet export de comparaison est indépendant des décisions datées de l’audit. Le régénérer après correction du YAML peut modifier les écarts. Aucun courriel externe n’est importé.

Pour recréer le rapport avec Python 3 et PyYAML, cloner les sources manquantes sous `tmp/` avec les noms ci-dessous, puis exécuter `python scripts/comparer.py`. Le script utilise la base fournie dans `data/brokers.yaml`. Les sources et le rapport restent hors du suivi Git.

| Source | Dossier | Périmètre |
|---|---|---|
| [Optery](https://github.com/optery/optery-data-brokers-directory) | optery | Annuaire JSON |
| [Yael Grauer](https://github.com/yaelwrites/big-ass-data-broker-opt-out-list) | big-ass-data-broker-opt-out-list | Rubriques People Search Sites |
| [moderatedan](https://github.com/moderatedan/DataBrokerOptOut) | DataBrokerOptOut | Fiches JSON |
| [k7cfo](https://github.com/k7cfo/remove-your-data) | remove-your-data | Lignes avec URL directe dans references/brokers.md |
| [stephenlthorn](https://github.com/stephenlthorn/auto-identity-remove) | auto-identity-remove | Rapport broker-health.json |

Respecter les licences de chaque source, notamment CC BY-NC-SA 4.0 pour Optery et la liste de Yael Grauer. Le détail des données reprises figure dans [Sources et licences](SOURCES.md).


## Contrôle des formulaires dynamiques

Sélectionner **Seconde vérification** pour retrouver les 18 fiches réexaminées dans Chromium. Chaque aperçu précise si la page s’est affichée, si le lien est seulement documenté ou si le retrait reste à confirmer. Un portail de groupe ne garantit pas la suppression sur chaque marque. Le contact publié s’affiche séparément du destinataire configuré et ne le remplace pas lors de l’envoi.

La commande `python scripts/rapports.py` produit le détail dans `tmp/verification-18.csv` ainsi que le bilan des 77 fiches dans `tmp/audit-liens.csv` et l’annuaire dans `tmp/annuaire-europe.csv`.

## Brouillons de demande de procédure

Ouvrir [Brouillons](http://localhost:8080/brouillons) ou suivre le lien depuis l’aperçu d’une des sept fiches concernées. Les quatre brouillons sont disponibles en français par défaut et [en anglais](http://localhost:8080/brouillons?lang=en). Les adresses de repli sont fixes. Le message à Mississippi Tornado Alley regroupe AdvancedBackgroundChecks, FastPeopleSearch, SearchPeopleFree et USPhoneBook.

**Aperçu des 4 brouillons** affiche les destinataires, les objets, les textes complets et la signature en [français](http://localhost:8080/brouillons/apercu?lang=fr) ou en [anglais](http://localhost:8080/brouillons/apercu?lang=en). Si le message ou la signature a changé, **Enregistrer et voir les 4 brouillons** sauvegarde les modifications localement avant la relecture. Le sommaire mène à chaque message. Les signatures manquantes et les fins personnalisées sont signalées. **Modifier** rouvre le brouillon dans la langue choisie. L’aperçu ne permet aucun envoi.

**Télécharger le PDF** crée un document A4 dans la langue affichée à partir des dernières versions enregistrées. Chaque message commence sur une nouvelle page avec son destinataire, son objet et son texte intégral, signature comprise. Les signatures à compléter restent signalées. Chrome ou Chromium doit être accessible à Eraser. Le rendu est local, sans envoi de courriel. Le fichier téléchargé contient les coordonnées et signatures visibles dans les messages.

**ZIP non chiffré** réunit le même récapitulatif et quatre fichiers `.eml` dans une archive locale non chiffrée. Les cinq fichiers utilisent les mêmes versions enregistrées au moment du téléchargement. Chaque message porte le marqueur de brouillon `X-Unsent: 1` et le code de langue `fr` ou `en`. Les fins personnalisées sont conservées. Si la signature manque, le marqueur à compléter reste dans le texte. Le téléchargement ne déclenche aucun envoi.

**Télécharger un ZIP protégé par mot de passe** chiffre séparément les quatre messages et le PDF avec [ZIP AES-256](https://pkg.go.dev/github.com/yeka/zip). Saisir deux fois une phrase de passe unique de 12 à 256 caractères, puis choisir **Télécharger le ZIP chiffré**. Eraser utilise le mot de passe pour cet export local sans l’enregistrer. Le conserver séparément pour ouvrir les fichiers avec un lecteur compatible comme [7-Zip](https://www.7-zip.org/). Les noms et les tailles restent visibles, les messages portent donc des noms neutres comme `brouillon-01-fr.eml`. Le chiffrement concerne uniquement cette archive. Les brouillons locaux et les téléchargements antérieurs restent inchangés.

Choisir **Français** ou **English** dans l’éditeur ou en relecture. Le passage à l’autre langue enregistre les modifications en cours. Les deux versions sont indépendantes et les modifications ne sont pas traduites automatiquement. La langue choisie est conservée lors du passage à un autre contact. Après un envoi ou pendant sa confirmation par le serveur, Eraser bloque l’envoi de l’autre version au même contact.

Modifier l’objet et le corps du message, puis utiliser **Enregistrer** ou **Enregistrer et relire**. Les modifications restent sur cet appareil dans la table SQLite `inquiry_drafts` de la base d’historique. Elles sont conservées en clair. La relecture permet aussi de télécharger la version enregistrée au format EML sans compte Gmail.

### Signature commune

Dans [Mes brouillons](http://localhost:8080/brouillons#signature), renseigner **Ma signature** (jusqu’à 500 caractères sur une ou plusieurs lignes), puis cliquer sur **Appliquer aux brouillons**. Les formules « Cordialement » et « Kind regards » sont déjà dans les textes. Les sauvegardes, y compris lors du changement de langue après modification, appliquent aussi la signature aux quatre messages dans les deux langues. Elle est enregistrée en clair dans la base SQLite locale.

Une fin de message modifiée à la main est préservée. Pour réactiver la signature commune sur ce texte, mettre `[Prénom et nom]` ou `[Full name]` seul en dernière ligne, selon la langue, et enregistrer. **Retirer la signature** rétablit ces marqueurs sur les versions concernées. Les messages envoyés ou en cours d’envoi restent intacts.

### Envoi individuel

Un envoi depuis Eraser exige une messagerie configurée, le remplacement de la signature entre crochets, une confirmation explicite sur l’écran de relecture et un clic sur **Envoyer ce message**. Chaque envoi concerne un seul contact. Le statut reste dans Brouillons pour garder ces échanges séparés des demandes d’effacement. En cas d’interruption, vérifier le dossier des messages envoyés. Eraser ne relance pas ces messages automatiquement.
