# Notes sur l’annuaire et l’audit du 26 décembre 2026

## Périmètre

L’interface française affiche 1 038 fiches. La base initiale comporte 764 entrées. Le catalogue européen en comporte 276, dont deux déjà présentes dans la base initiale (AudienceRate et Emailmovers). Le rapprochement explicite empêche de les compter deux fois. Criteo et PagesBlanches, autrefois inscrits directement dans la page, font partie des 276. La hausse nette par rapport à la première interface française est donc de 272 fiches.

Le classement indique le marché ou le service local identifié. Il ne prouve ni le pays du siège, ni l’applicabilité du RGPD, ni la présence de données sur une personne. Des filiales d’un même groupe peuvent avoir des démarches distinctes. Les sociétés de prospection côtoient des annuaires, des prestataires publicitaires et des services de solvabilité. L’inclusion dans l’annuaire ne suffit pas à qualifier juridiquement un organisme de courtier.

| Activité | France | Europe, France incluse |
|---|---:|---:|
| Prospection et fichiers marketing | 39 | 153 |
| Données professionnelles | 18 | 59 |
| Annuaires | 7 | 34 |
| Publicité | 9 | 10 |
| Solvabilité et évaluation du risque | 0 | 20 |
| Total | 73 | 276 |

Dix-huit pays sont représentés, y compris le Royaume-Uni et la Suisse. Trois services sont classés à l’échelle européenne sans attribution nationale. Les 36 procédures dédiées comprennent aussi des demandes d’accès, des désabonnements et des retraits d’annuaire. Les 182 pages de confidentialité et 58 sites ou mentions légales sont des points de départ. Sur les 276 adresses, 269 ont répondu HTTP 200 et sept ont refusé la lecture automatisée (Infonet, Pappers, Verif, PagesBlanches, 192.com, Moneyhouse et Firmen-Radar).

## Provenance et maintenance

- [europe.json](data/europe.json) contient les sources et les liens publics retenus. Les pistes viennent notamment de [Datenanfragen, sous CC0](https://github.com/datenanfragen/data/tree/188698cab26841d712b87f87e492c5aeab623bfe), du [registre britannique NoDossier](https://nodossier.com/brokers) et des sites des organismes. Le champ `source` pointe sur une référence de départ ou sur la procédure elle-même. La réponse HTTP concerne `url`.
- Les identifiants sont stables. Utiliser `existing` pour faire le lien avec un identifiant du [fichier historique](data/brokers.yaml). Une nouvelle fiche européenne sans ce champ reste hors de la liste de diffusion. Les 274 fiches manuelles sont propres à l’interface française. Elles ne sont pas comptées par la commande `list-brokers`.
- [audit.json](data/audit.json) conserve le résultat initial et les variantes dans l’ordre des vérifications. Le champ `evidence` signale un recoupement complémentaire. Les sites sources de la comparaison sont documentés dans le [guide](VERSION-FR.md). Leurs licences et les liens repris sont détaillés dans [Sources et licences](SOURCES.md).
- [catalog.go](data/catalog.go) embarque les deux jeux de données dans le binaire. Après modification, exécuter `go test ./...` puis recompiler et redémarrer. Les tests contrôlent notamment les liens, les correspondances et l’exclusion des destinataires désactivés.
- Exécuter `python scripts/rapports.py` pour reconstruire les trois exports dans `tmp/` depuis les données locales. Cette commande ne visite aucun site. Les 156 lignes de l’audit correspondent aux associations entre fiches et URL, dont trois réutilisations d’une même adresse.

### Ajout du 28 décembre 2026

81 fiches européennes viennent de la liste de [f-ck_data_brokers](https://github.com/gary23w/f-ck_data_brokers), sous licence MIT. Les 83 candidates ont été comparées à notre annuaire par nom et par domaine. MV Group (Profilia) y figurait déjà. Iberinform a été écarté, car son site était indisponible.

Chaque site a été relu, avec Chromium ou en extrayant le texte des PDF si nécessaire. Le champ `contact` est renseigné pour 71 fiches, uniquement quand l’adresse a été lue ce jour-là sur une page de l’organisme ou de son éditeur. Cinq adresses diffèrent de la liste d’origine : Clever Big Data, Legendmarketing, My Data Choices, Tagadamedia et The Wave. Hormis My Data Choices, il s’agit alors du contact général. Les dix autres fiches renvoient vers une page sans contact confirmé. Aucun message ni formulaire n’a été envoyé, la délivrabilité reste donc à vérifier. Ces contacts ne rejoignent jamais les envois groupés.

## Audit des 77 divergences

Les 153 URL distinctes ont fait l’objet de requêtes GET en lecture seule. Le contrôle a examiné les redirections, les titres et le contenu disponible sans soumettre de formulaire. Le code final était 200 pour 99 adresses, 403 pour 42 et 404 pour neuf. Trois adresses n’ont pas répondu malgré un second essai. Un code 200 peut aussi correspondre à un formulaire vide ou retiré. Le contrôle ne valide ni le fonctionnement d’une soumission ni la délivrabilité des adresses électroniques.

| Décision | Nombre | Interprétation |
|---|---:|---|
| Remplacé | 31 | Nouvelle destination appliquée dans le YAML, parfois à partir d’une troisième source officielle. |
| Conservé | 28 | La page initiale reste privilégiée. Certaines procédures sont référencées par le site officiel mais bloquent le contrôle automatisé. |
| Équivalents | 10 | Même contenu ou même destination après redirection. |
| À revoir | 7 | Attribution, disponibilité ou nature du formulaire incertaine. Ne pas transmettre de données avant vérification. |
| Indisponible | 1 | Les deux anciennes routes Explorium échouent. La [notice officielle](https://www.explorium.ai/privacy/) annonce une cessation au 31 décembre 2026 et indique que les demandes ne sont plus acceptées. L’entrée reste visible pour l’historique, avec envoi désactivé. |

Par exemple, la [page de contact Claritas](https://claritas.com/contact/) désigne le formulaire sans extension. Le [portail Anteriad](https://anteriad.com/privacy-portal) distingue les demandes sur les données du simple désabonnement. [The Org](https://theorg.com/opt-out) décrit une opposition à l’ajout de données, qui ne vaut pas confirmation d’effacement.

## Seconde vérification des 18 cas du 26 décembre 2026

Les 36 adresses d’origine ont été ouvertes dans Chromium avec JavaScript. Les pages affichées ont été examinées sans remplir les formulaires. Leurs titres et leurs codes HTTP seuls ne suffisent pas à confirmer une procédure. Les codes du premier passage restent dans `checks.http`. Le second passage est consigné dans `checks.browser` et les vérifications complémentaires dans `review.extra`. La colonne « Décision » indique le choix du lien, indépendant de la disponibilité du formulaire.

Les identifiants de déclaration renvoient au [registre californien de 2026](https://privacy.ca.gov/resources/data-broker-registry/) et à son [export officiel](https://cppa.ca.gov/data_broker_registry/registry.csv). Les [déclarations de 2025](https://cppa.ca.gov/data_broker_registry/registry2025.csv) et [de 2024](https://cppa.ca.gov/data_broker_registry/registry2024.csv) permettent de recouper les changements de marque et d’adresse. Ces références américaines aident à identifier les interlocuteurs. Elles ne démontrent pas que le formulaire prend en charge les demandes RGPD.

Les contacts de repli sont destinés à demander la procédure applicable. Aucun destinataire SMTP n’a été modifié. Pour DMS, Infofree et Social Catfish en particulier, éviter l’adresse d’envoi historique (fiscalité, comptabilité ou accueil). Utiliser la procédure affichée ou contacter manuellement le service publié. Les quatre marques de Mississippi Tornado Alley ont le même contact. Préciser le domaine concerné et éviter les demandes en double.

### Formulaire affiché (4)

- **[Connected Investors LLC](https://firstam.service-now.com/x_farf2_dp_request_ci_opt_out.do?sysparm_id=6d6e7e8edb3e3158665f182813961985)** — Le formulaire ServiceFirst identifie Connected Investors et permet de refuser la vente et le partage. L’autre adresse refuse l’accès malgré une réponse HTTP 200. [Source](https://connectedinvestors.com/privacy-policy) · registre nº 1328 · dataprivacy@connectedinvestors.com
- **[Digital Media Solutions, LLC](https://dms-privacy.my.onetrust.com/webform/506f8b15-11ff-4f18-95fa-48ff903e623f/4268d0f0-bd98-4afb-b33a-a7a922ae182a)** — Le formulaire OneTrust affiche DMS et le même contact consommateurs que la politique officielle. Le chargement de DMSUnsub est resté non concluant. Éviter la boîte fiscale de la fiche. [Source](https://digitalmediasolutions.com/privacy-policy) · registre nº 1220 · ConsumerInquiries@dmsgroup.com
- **[DUN & BRADSTREET Inc](https://submit-irm.trustarc.eu/services/validation/ba81b98f-997d-4216-b4cc-d64cf261b082)** — Le formulaire TrustArc identifie Dun & Bradstreet et figure dans sa déclaration. Le lien NetWise est périmé. Utiliser le formulaire D&B de préférence à la boîte NetWise. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1507 · privacyofficer@dnb.com
- **[WINR Data B.V.](https://privacy.winrcorp.com/)** — Les deux anciens formulaires OneTrust sont retirés. Le portail publié par WINR Nexus affiche le choix du pays et la demande de suppression ou d’opposition. Vérifier l’entité applicable. [Source](https://www.winrdata.com/privacy-policy/nexus/) · privacy@winrdata.com

### Portail du groupe (2)

- **[Addresses.com](https://suppression.peopleconnect.us/)** — Intelius déclare ce domaine. Le portail PeopleConnect couvre Intelius et permet de masquer des rapports. La couverture de cette marque et des résultats par adresse ou téléphone reste à confirmer. [Source](https://peopleconnect.us/people-search/) · registre nº 1242 · legal@intelius.com
- **[ZabaSearch](https://suppression.peopleconnect.us/)** — Intelius déclare ce domaine. Le portail PeopleConnect couvre Intelius et permet de masquer des rapports. La couverture de cette marque et des résultats par adresse ou téléphone reste à confirmer. [Source](https://peopleconnect.us/people-search/) · registre nº 1242 · legal@intelius.com

### Notice accessible (1)

- **[Infofree.Com LLC](https://infofree.com/privacy-policy/)** — La politique indique le lien « Remove My Name/Opt-Out » en pied de page. Sa destination est bloquée, comme les deux liens initiaux. La politique publie un numéro pour les questions. Éviter la boîte comptable. [Source](https://infofree.com/) · +1 877 702 2474

### Référence officielle (4)

- **[6SENSE INSIGHTS Inc](https://6sense.com/privacy-center/)** — Les deux pages sont déclarées par 6sense. Le centre de confidentialité est le point de départ. Le navigateur a rencontré un contrôle de sécurité sur les deux pages. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1065 · privacy@6sense.com
- **[SOCIAL CATFISH LLC](https://www.socialcatfish.com/opt-out/?id=request_optout)** — La déclaration de 2025 indique le lien avec le paramètre request_optout. Les deux variantes restent bloquées. Le registre 2026 donne un contact dédié, distinct de la boîte de bienvenue. [Source](https://cppa.ca.gov/data_broker_registry/registry2025.csv) · registre nº 1766 · PrivacyRequests@socialcatfish.com
- **[Spy Dialer, Inc.](https://www.spydialer.com/optout)** — La notice officielle désigne le second lien pour le retrait. Les deux chemins convergent vers le même contrôle de sécurité. [Source](https://www.spydialer.com/donotsell.aspx) · registre nº 1393 · info@spydialer.com
- **[BeenVerified](https://www.beenverified.com/svc/optout/search/comprehensive_optouts)** — Les deux chemins initiaux convergent. BeenVerified indique une démarche groupée dans les registres 2025 et 2026. Accès direct bloqué sur cette page également. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1322 · privacy@beenverified.com

### Non résolu (7)

- **[AdvancedBackgroundChecks](https://www.advancedbackgroundchecks.com/removal)** — Les deux variantes sont bloquées et aboutissent à des chemins distincts. Le contact de Mississippi Tornado Alley est commun aux quatre sites. Préciser le domaine concerné. Le formulaire de retrait reste à vérifier. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1366 · privacy@mtalley.zendesk.com
- **Blue Action** — Le premier formulaire affiche une erreur. La seconde adresse et la page déclarée renvoient 404. Le certificat de l’ancien portail est invalide. Demander une procédure actuelle au contact déclaré avant de transmettre des données. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1478 · info@blueaction.io
- **[FastPeopleSearch](https://www.fastpeoplesearch.com/removal)** — Les deux chemins convergent vers le même contrôle de sécurité. Le contact de Mississippi Tornado Alley est commun aux quatre sites. Préciser le domaine concerné. Le formulaire de retrait reste à vérifier. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1366 · privacy@mtalley.zendesk.com
- **[SearchPeopleFree](https://www.searchpeoplefree.com/optout)** — Les deux variantes sont bloquées et aboutissent à des chemins distincts. Le contact de Mississippi Tornado Alley est commun aux quatre sites. Préciser le domaine concerné. Le formulaire de retrait reste à vérifier. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1366 · privacy@mtalley.zendesk.com
- **[USPhonebook](https://www.usphonebook.com/opt-out)** — Les deux chemins convergent vers le même contrôle de sécurité. Le contact de Mississippi Tornado Alley est commun aux quatre sites. Préciser le domaine concerné. Le formulaire de retrait reste à vérifier. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1366 · privacy@mtalley.zendesk.com
- **[MyLife](https://www.mylife.com/ccpa/index.pubview)** — Les deux formulaires et la politique sont bloqués. Insightbridge déclare MyLife et un contact de support. Demander le lien actuel avant tout partage de données. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1387 · membersupport@mylife.com
- **[Nuwber](https://nuwber.com/removal/link)** — Le retrait, l’opposition et la politique publiée au registre sont bloqués. Le support déclaré permet de demander la procédure adaptée. [Source](https://privacy.ca.gov/resources/data-broker-registry/) · registre nº 1042 · support@nuwber.com
