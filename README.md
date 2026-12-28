# Eraser · Mes démarches RGPD

Eraser est une application locale en français pour trouver comment contacter un organisme, préparer une demande d’effacement ou d’opposition à la prospection et suivre ses démarches. Elle privilégie les procédures françaises et européennes.

**Vous pouvez consulter l’annuaire, rédiger les quatre brouillons bilingues et les exporter sans configurer de messagerie.**

[Installation](#installation) · [Guide détaillé](VERSION-FR.md) · [Sources et audit des liens](ANNOTATIONS.md) · [Contribuer](#contribuer)

![Annuaire d’Eraser filtré sur la France, avec les démarches proposées pour Criteo et PagesBlanches](docs/annuaire-fr.png)

## Installation

Installez [Go](https://go.dev/dl/) avec la sélection automatique de la chaîne de compilation activée. Le fichier [go.mod](go.mod) indique la version cible. Chrome ou Chromium est nécessaire pour produire le PDF, y compris dans les archives ZIP.

Téléchargez et décompressez ce dépôt, ou clonez-le avec Git. Ouvrez un terminal à la racine du projet, dans le dossier contenant `go.mod` et `data/`.

```sh
go build -o eraser ./cmd/eraser
./eraser serve
```

Sous Windows, utilisez `go build -o eraser.exe ./cmd/eraser` puis `.\eraser.exe serve`.

Ouvrez [http://localhost:8080](http://localhost:8080). Le serveur écoute sur `127.0.0.1`. Si le port est occupé, lancez `./eraser serve --port 8081` et ouvrez [localhost:8081](http://localhost:8081). Pour arrêter le serveur, utilisez **Ctrl+C**.

> [!IMPORTANT]
> Si vous avez déjà utilisé Eraser, vérifiez avant de redémarrer si un envoi groupé est en attente dans `~/.eraser/pending_job.json`. Le serveur peut le reprendre automatiquement lorsque la messagerie est configurée. Les quatre brouillons de demande de procédure sont exclus des envois groupés.

## Première démarche

1. Dans l’[annuaire](http://localhost:8080/), recherchez un organisme ou sélectionnez **France** ou **Europe (France incluse)**.
2. Choisissez **Consulter** pour trouver une démarche sur le site de l’organisme, ou **Aperçu** pour relire une demande par courriel. Vérifiez le destinataire et la source avant de communiquer des données personnelles.
3. Si la procédure reste incertaine, consultez les [brouillons de demande d’information](http://localhost:8080/brouillons). Ils demandent comment exercer vos droits, sans solliciter de recherche nominative ni d’effacement immédiat.
4. Si vous choisissez d’envoyer depuis l’interface française, configurez la messagerie et confirmez chaque message individuellement. L’[historique](http://localhost:8080/#suivi) suit les tentatives d’envoi des demandes d’effacement. Les quatre demandes d’information ont leur propre suivi dans **Brouillons**.

Un courriel envoyé ne confirme pas la suppression des données.

## Après l’envoi

La page [Suivi](http://localhost:8080/suivi) reprend chaque demande RGPD envoyée depuis Eraser, y compris celles déjà présentes dans l’historique. Pour une démarche faite sur un site externe, ouvrez la fiche de l’organisme et choisissez **Suivre cette démarche**.

- **Échéance** : un mois à compter de l’envoi, ou trois mois si l’organisme annonce une prolongation.
- **Réponse reçue** : collez le texte. Eraser propose une lecture en français ou en anglais, que vous confirmez ou corrigez.
- **Courrier adapté** : relance, réponse à une demande de pièce d’identité, d’informations ou de formulaire, demande de motifs, puis dernier courrier avant plainte. Chaque texte est modifiable, en français ou en anglais.
- **Plainte** : la chronologie se télécharge en texte pour préparer une [plainte à la CNIL](https://www.cnil.fr/fr/plaintes).

**Rien ne part sans votre action.** La commande `./eraser suivi` affiche les échéances dans le terminal.

## Brouillons et exports

Les quatre messages couvrent sept sites. Le premier regroupe AdvancedBackgroundChecks, FastPeopleSearch, SearchPeopleFree et USPhoneBook. Les trois autres sont destinés à Blue Action, MyLife et Nuwber.

Choisissez **Français** ou **English**, modifiez l’objet et le texte, puis renseignez **Ma signature**. Chaque langue conserve ses propres modifications. La signature commune s’applique aux deux langues et préserve les fins de message personnalisées.

L’[aperçu global](http://localhost:8080/brouillons/apercu) permet de contrôler les destinataires, les textes et les signatures avant de télécharger les versions enregistrées.

| Export | Contenu |
| --- | --- |
| EML individuel | Un brouillon à ouvrir dans un logiciel de messagerie, depuis l’écran de relecture |
| PDF | Les quatre messages au format A4, chacun sur une nouvelle page |
| ZIP non chiffré | Les quatre fichiers `.eml` et le PDF |
| ZIP protégé par mot de passe | Les cinq fichiers chiffrés en AES-256, avec des noms de messages numérotés |

Pour le ZIP protégé, saisissez deux fois une phrase de passe de 12 à 256 caractères. Eraser ne la conserve pas. Gardez-la séparément et utilisez un lecteur compatible comme [7-Zip](https://www.7-zip.org/). Les noms et les tailles des fichiers restent visibles. **Aucun export ne déclenche d’envoi.**

## Données locales

| Emplacement par défaut | Contenu |
| --- | --- |
| `~/.eraser/config.yaml` | Profil et paramètres de messagerie en clair |
| Trousseau du système | Mots de passe de messagerie. Sans trousseau disponible, ils restent en clair dans `config.yaml` |
| `~/.eraser/history.db` | Base SQLite contenant l’historique, le suivi, les réponses collées, les brouillons modifiés et la signature en clair |
| `~/.eraser/pending_job.json` | État d’un éventuel envoi groupé interrompu |

Si votre configuration contient déjà un mot de passe en clair, `./eraser trousseau` le déplace.

Le chiffrement protège uniquement l’archive choisie. Gardez les fichiers locaux, les exports et les captures contenant des données personnelles hors de votre dépôt Git. Pour partager un exemple de configuration, utilisez [config.example.yaml](config.example.yaml).

L’interface avancée en anglais et la commande `send` proposent aussi des envois groupés. Pour simuler une campagne en ligne de commande, utilisez `./eraser send --dry-run`.

## Annuaire et sources

L’interface française réunit **1 038 fiches**, dont **276 fiches européennes** (France incluse) et **73 fiches classées en France**. Ce total comprend des annuaires, des prestataires publicitaires et des services de données professionnelles. Les 274 fiches ajoutées pour des démarches manuelles restent hors des listes de diffusion.

L’[audit documenté](ANNOTATIONS.md) porte sur 77 fiches dont les liens divergeaient entre les sources. Dix-huit ont fait l’objet d’un second contrôle. Sept restent à vérifier. Une page accessible ne garantit ni le fonctionnement du formulaire ni la prise en charge d’une demande.

Le filtre géographique indique le marché identifié. Vérifiez la situation de l’organisme avant d’utiliser un modèle. Pour consulter les textes de référence, voir [les droits des personnes sur le site de la CNIL](https://www.cnil.fr/fr/reglement-europeen-protection-donnees/chapitre3).

## Contribuer

Pour signaler un lien obsolète, indiquez le nom de l’organisme, le pays, la page officielle et la date de vérification. Retirez les données personnelles de vos exemples et captures.

| Fichier | Rôle |
| --- | --- |
| [data/brokers.yaml](data/brokers.yaml) | Annuaire historique |
| [data/europe.json](data/europe.json) | Fiches européennes, procédures et sources |
| [data/audit.json](data/audit.json) | Contrôles de liens et décisions |
| [internal/web/fr/drafts.json](internal/web/fr/drafts.json) | Modèles des quatre messages en français et en anglais |
| [VERSION-FR.md](VERSION-FR.md) | Utilisation détaillée et comparaison des annuaires tiers |

Après une modification, lancez les tests et recompilez l’application avant de la redémarrer.

```sh
go test ./...
go vet ./...
go build -o eraser ./cmd/eraser
```

Pour tester aussi le rendu PDF avec Chrome ou Chromium, lancez `ERASER_TEST_PDF=1 go test -count=1 ./internal/web` sous Linux ou macOS. Pour produire les rapports CSV dans `tmp/`, exécutez `python3 scripts/rapports.py` avec Python 3.

## Origine et licences

Eraser est distribué sous [licence MIT](LICENSE). Cette version française est dérivée de [digisamroc/eraser](https://github.com/digisamroc/eraser). Le [README du projet d’origine](https://github.com/digisamroc/eraser/blob/ff6cd50e84dfca809a2e08c18b9358a7b3e2e448/README.md#license) indique une licence MIT. Le suivi après envoi s’inspire de [f-ck_data_brokers](https://github.com/gary23w/f-ck_data_brokers), également sous licence MIT. Son fonctionnement a été réécrit en Go et adapté au RGPD.

Cette licence ne couvre pas les données issues de sources tierces. Une partie des liens est soumise à une licence **non commerciale** : consultez [les sources et licences des données](SOURCES.md) avant de les réutiliser. Consultez [la provenance des fiches](ANNOTATIONS.md) et [la liste des sources comparées](VERSION-FR.md#comparer-les-sources).
