"""Export local des fiches annotées sans téléchargement ni envoi de courriel."""
import csv
import json
from collections import Counter
from pathlib import Path

root = Path(__file__).resolve().parents[1]
output = root / "tmp"
output.mkdir(exist_ok=True)


def save(filename, headers, rows):
    with (output / filename).open("w", newline="", encoding="utf-8-sig") as file:
        writer = csv.writer(file)
        writer.writerow(headers)
        for row in rows:
            writer.writerow(["'" + v if isinstance(v, str) and v.startswith(("=", "+", "-", "@")) else v for v in row])


audit = json.loads((root / "data/audit.json").read_text(encoding="utf-8"))
europe = json.loads((root / "data/europe.json").read_text(encoding="utf-8"))
save("audit-liens.csv",
     ["Fiche", "Date", "Décision", "URL retenue", "Annotation", "Recoupement",
      "Origine", "URL contrôlée", "HTTP", "URL finale"],
     ([key, item["checked"], item["status"], item["url"], item["note"],
       item.get("evidence", ""), "Alternative" if i else "Eraser",
       check["url"], check["http"], check["final"]]
      for key, item in audit.items() for i, check in enumerate(item["checks"])))
save("annuaire-europe.csv",
     ["Nom", "Zone", "Activité", "Démarche", "Adresse", "Source", "Date", "HTTP", "Fiche existante"],
     ([item[k] for k in ("name", "country", "category", "route", "url", "source", "checked", "http")]
      + [item.get("existing", "")] for item in europe))
print("Audit", Counter(item["status"] for item in audit.values()))
print("Europe", Counter(item["http"] for item in europe))

# Distinguish the declared contact from the sender's configured recipient.
save("verification-18.csv",
     ["Fiche", "Date", "Résultat", "Décision", "URL de la fiche", "Contact publié",
      "Registre CA 2026", "Preuve", "Autre page", "Observation", "Navigateur (liens initiaux)",
      "Pages supplémentaires"],
     ([key, item["checked"], review["result"], item["status"], item["url"],
       review["contact"], review["registry"], item["evidence"], review["fallback"],
       item["note"], " | ".join(c["browser"] + " · " + c["url"] for c in item["checks"]),
       " | ".join(c["http"] + " · " + c["url"] for c in review["extra"])]
      for key, item in audit.items() if (review := item.get("review"))))
