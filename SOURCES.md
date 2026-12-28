# Sources et licences des données

La [licence MIT](LICENSE) couvre le code d’Eraser. Les données viennent aussi de projets tiers, qui gardent leurs propres conditions. Cette notice accompagne le dépôt et les archives publiées. Elle décrit les reprises constatées le 28 décembre 2026 et ne constitue pas un avis juridique.

## Données présentes dans Eraser

| Source | Licence | Ce qui est repris | Fichiers |
|---|---|---|---|
| [digisamroc/eraser](https://github.com/digisamroc/eraser) | MIT, d’après son README | Annuaire historique de 764 fiches | `data/brokers.yaml` |
| [Optery Data Brokers Directory](https://github.com/optery/optery-data-brokers-directory), © 2025 Optery, Inc. | [CC BY-NC-SA 4.0](https://creativecommons.org/licenses/by-nc-sa/4.0/) | Liens de retrait relevés pour 74 fiches | `data/audit.json`, `data/brokers.yaml` |
| [DataBrokerOptOut](https://github.com/moderatedan/DataBrokerOptOut) | MIT | Quelques liens de retrait comparés | `data/audit.json`, `data/brokers.yaml` |
| [remove-your-data](https://github.com/k7cfo/remove-your-data), © 2026 Nick Newsom (@k7cfo) | [Apache 2.0](https://www.apache.org/licenses/LICENSE-2.0) | Quelques liens de retrait comparés | `data/audit.json`, `data/brokers.yaml` |
| [Datenanfragen](https://github.com/datenanfragen/data) | CC0 1.0 | Pistes et références pour 54 fiches | `data/europe.json` |
| [f-ck_data_brokers](https://github.com/gary23w/f-ck_data_brokers), © 2026 The fuck_data_brokers contributors | MIT, mêmes termes que [LICENSE](LICENSE) | Pistes pour 81 fiches et principe du suivi | `data/europe.json`, `internal/followup` |

Les autres fiches européennes viennent des sites des organismes. Le [registre NoDossier](https://nodossier.com/brokers) a aussi servi à repérer des organismes. Aucune fiche ne le cite comme source.

## Optery : portée et modifications

Aucune description ni aucun guide d’Optery n’a été repris. Six contacts relevés dans `data/audit.json` figurent aussi chez Optery, sans que leur origine ait pu être établie : `6sense-insights`, `connected-investors`, `social-catfish`, `winr-data-bv`, `beenverified` et `mylife`. Seuls des liens de retrait ont été comparés aux nôtres, puis contrôlés. Eraser y a ajouté les réponses HTTP, les décisions et les annotations. Optery n’a ni validé ni approuvé ce travail.

Par précaution, considérez les liens listés ci-dessous comme soumis à la licence CC BY-NC-SA 4.0 : attribution, usage non commercial et partage dans les mêmes conditions. **Pour un usage commercial, retirez-les ou demandez l’accord d’Optery.**

- **Liens cités dans `data/audit.json` (74 fiches)** : `33across`, `6sense-insights`, `accurate-append`, `acxiom`, `addresses`, `advancedbackgroundchecks`, `aidentified`, `alliant-cooperative-data-solutions`, `anchor-computer`, `anteriad`, `apihub`, `audience-acuity`, `bdo-usa-llp`, `blue-action`, `censia`, `civis-analytics`, `claritas`, `clay-labs`, `cognism`, `connected-investors`, `datadelivers`, `datanyze`, `decisionlinks`, `digital-media-solutions`, `dt-client-services`, `dun-bradstreet`, `erepublic`, `explorium`, `fastpeoplesearch`, `fifty-technology`, `heartbeatai`, `hunter-web-services`, `infofreecom`, `infomatics`, `instantcheckmate`, `intelius`, `intentgine`, `intentmacro`, `jd-power-a-corporation-of-delaware`, `komodo-health`, `leadiq`, `lookify`, `mylife`, `neighborwho`, `nielsen`, `optimal-fusion`, `orgio`, `people-data-labs`, `peopleconnect`, `placeiq`, `private-records`, `pulsepoint`, `qualfon`, `salesintel-research`, `searchbug`, `searchpeoplefree`, `share-local-media`, `snovio`, `social-catfish`, `spy-dialer`, `the-open-data-people`, `the-people-searchers`, `truth-now`, `truthfinder`, `tunnl`, `uplead`, `us-marketing-group`, `usphonebook`, `valassis-direct-mail`, `veeva-systems`, `we-inform`, `winr-data-bv`, `wiza`, `zabasearch`.
- **Liens retenus dans `data/brokers.yaml` (28 fiches)** : `33across`, `accurate-append`, `acxiom`, `addresses`, `beenverified`, `blue-action`, `clay-labs`, `datadelivers`, `digital-media-solutions`, `dt-client-services`, `dun-bradstreet`, `erepublic`, `fifty-technology`, `infomatics`, `instantcheckmate`, `intelius`, `leadiq`, `optimal-fusion`, `orgio`, `people-data-labs`, `private-records`, `spy-dialer`, `the-people-searchers`, `truth-now`, `truthfinder`, `tunnl`, `we-inform`, `zabasearch`.

Certains de ces liens figurent aussi dans d’autres sources. D’autres liens de l’annuaire historique coïncident avec ceux d’Optery, mais ils étaient déjà présents dans le projet d’origine.

## Sources consultées sans reprise

- [Big Ass Data Broker Opt-Out List](https://github.com/yaelwrites/big-ass-data-broker-opt-out-list) de Yael Grauer (CC BY-NC-SA 4.0) : d’après `scripts/comparer.py`, seuls les noms ont servi au rapport de comparaison local, sans lien ni texte. Neuf liens de `data/audit.json` figurent aussi dans cette liste.
- [auto-identity-remove](https://github.com/stephenlthorn/auto-identity-remove) de Stephen Thorn (MIT) : noms et états utilisés dans ce même rapport.

Ce rapport, `tmp/comparaison.csv`, et les copies des sources restent hors du dépôt et des archives. Il contient des données d’Optery : ne le publiez pas sans respecter sa licence.
