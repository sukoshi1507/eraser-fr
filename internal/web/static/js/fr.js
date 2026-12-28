"use strict";
const el = id => document.getElementById(id);
async function submitRequest(path, body) {
  const response = await fetch(path, {
    method: "POST",
    headers: {"X-CSRF-Token": document.querySelector('meta[name="csrf"]').content, Accept: "application/json"},
    body
  });
  if (!response.ok || !(await response.json()).ok) throw Error("Échec");
}

el("test")?.addEventListener("click", async event => {
  const button = event.currentTarget;
  button.disabled = true;
  el("result").textContent = "Test en cours…";
  try {
    await submitRequest("/setup/test/send");
    el("result").textContent = "Test envoyé. Vérifiez votre boîte de réception et vos indésirables.";
  } catch {
    el("result").textContent = "Test impossible. Vérifiez la messagerie et la validité de votre session.";
  } finally { button.disabled = false; }
});

if (el("directory")) {
  const entries = Array.from(el("catalog").children, node => node.dataset);
  const regions = {us:"États-Unis", global:"Monde", eu:"Europe"};
  const names = new Intl.DisplayNames(["fr"], {type:"region"});
  const track = b => document.querySelectorAll(".trackBroker").forEach(field => { field.value = b.id; });
  const country = code => code === "EU" ? "Europe" : names.of(code);
  const date = value => value.split("-").reverse().join("/");
  const countries = [...new Set(entries.map(b => b.country).filter(c => c && c !== "FR" && c !== "EU"))];
  for (const code of countries.sort((a,b) => country(a).localeCompare(country(b),"fr"))) {
    el("region").add(new Option(country(code),code));
  }
  const types = {"people-search":"Annuaire", "background-check":"Antécédents", marketing:"Marketing"};
  const statuses = {sent:"Envoyée", failed:"Échec", pending:"En attente"};
  const normalize = s => s.normalize("NFD").replace(/\p{M}/gu,"").toLowerCase();
  const size = 12;
  let page = 1;
  function show() {
    const term = normalize(el("search").value.trim());
    const region = el("region").value, filter = el("state").value;
    const matches = entries.filter(b =>
      (!region || region === b.region || region === b.country) &&
      (!filter || filter === b.status || (filter === "match" && b.sources) ||
        (filter === "conflict" && b.audit) ||
        (filter === "second" && b.result) ||
        (filter === "review" && b.audit === "À revoir") ||
        (filter === "replaced" && b.audit === "Remplacé") ||
        (filter === "direct" && b.route === "Démarche spécifique")) &&
      normalize([b.name,b.site,b.email,b.url,b.country && country(b.country),types[b.category] || b.category].join(" ")).includes(term));
    const pages = Math.max(1, Math.ceil(matches.length / size));
    page = Math.min(page,pages);
    el("count").textContent = matches.length + (matches.length === 1 ? " organisme" : " organismes");
    el("page").textContent = "Page " + page + " sur " + pages;
    el("prev").disabled = page === 1;
    el("next").disabled = page === pages;
    const rows = el("rows");
    rows.replaceChildren();
    if (!matches.length) rows.textContent = "Aucun résultat. Essayez une autre zone ou un autre nom.";
    for (const b of matches.slice((page-1)*size,page*size)) {
      const row = document.createElement("article");
      row.className = "row";
      row.innerHTML = '<i aria-hidden="true"></i><div><strong></strong><span></span></div><button>Aperçu →</button>';
      row.querySelector("i").textContent = b.name.slice(0,2).toUpperCase();
      row.querySelector("strong").textContent = b.name;
      row.querySelector("span").textContent = [b.country ? country(b.country) : regions[b.region] || b.region, types[b.category] || b.category,
        b.result || (b.audit ? "Audit · "+b.audit : b.route), b.http==="403" ? "Accès limité" : "", statuses[b.status], b.date].filter(Boolean).join(" · ");
      const button = row.querySelector("button");
      if (b.status === "manual") {
        button.textContent = "Consulter →";
        button.setAttribute("aria-label","Démarche pour " + b.name);
        button.onclick = () => {
          el("market").textContent = country(b.country)+" · "+b.category;
          el("entryName").textContent = b.name;
          el("purpose").textContent = ({
            "Démarche spécifique":"Consultez la démarche proposée et vérifiez sa portée avant de communiquer des informations.",
            "Confidentialité":"Dans la politique de confidentialité, recherchez les modalités d’exercice de vos droits.",
            "Site ou mentions légales":"Aucun formulaire dédié confirmé. Recherchez le contact chargé des données sur le site."
          })[b.route];
          el("destination").textContent = b.url;
          el("published").textContent = b.published ? "Contact publié · " + b.published : "";
          el("visit").href = b.url;
          el("check").textContent = "Contrôle du "+date(b.checked)+" · HTTP "+b.http+
            (b.http==="403" ? " · Lecture automatisée refusée, page à vérifier manuellement." : " · Page accessible, démarche non testée.");
          el("provenance").hidden = b.source === b.url;
          el("provenance").href = b.source;
          track(b);
          el("manual").showModal();
        };
      } else {
        button.setAttribute("aria-label","Aperçu pour " + b.name);
        button.onclick = () => preview(b);
      }
      rows.append(row);
    }
  }
  function refresh(){ page = 1; show(); }
  for(const id of ["region","state","search"]) el(id).oninput = refresh;
  function reset(){
    for(const id of ["region","state","search"]) el(id).value = "";
    refresh();
  }
  el("reset").onclick = reset;
  for(const [id,value] of [["conflicts","conflict"],["review","review"]]) {
    el(id).onclick = () => {reset();el("state").value=value;refresh();el("search").scrollIntoView({block:"center"});};
  }
  for(const id of ["prev","next"]) el(id).onclick = ()=>{
    page += id==="prev" ? -1 : 1;
    show();
    el("search").scrollIntoView({block:"center"});
  };
  function route(){
    const history = location.hash === "#suivi";
    el("directory").hidden = history;
    el("history").hidden = !history;
    if (!history) show();
  }
  window.addEventListener("hashchange",route);
  route();
  let active;
  const dialog = el("draft");
  el("close").onclick = () => dialog.close();
  async function preview(b) {
    active = b;
    track(b);
    el("name").textContent = b.name;
    el("inquiryLink").hidden = !b.inquiry;
    el("openInquiry").href = "/brouillons/"+encodeURIComponent(b.inquiry);
    el("recipient").textContent = b.disabled==="true" ? "Envoi désactivé" : "Destinataire envisagé · " + b.email;
    el("audit").textContent = b.audit ? "Contrôle du "+date(b.checked)+" · "+b.audit+". "+b.note : "";
    el("official").hidden = b.result ? !b.url : !(b.url || b.site);
    el("official").textContent = b.audit === "À revoir" ? "Lien historique non confirmé ↗" : "Consulter la procédure indiquée ↗";
    el("reviewInfo").hidden = !b.result;
    if (b.result) {
      el("reviewResult").textContent = b.result;
      el("contact").textContent = "Contact publié · " + b.contact +
        (b.email.toLowerCase() !== b.contact.toLowerCase() ? " — distinct du destinataire configuré." : "");
      el("registry").hidden = !b.registry;
      el("registry").textContent = "Registre californien · fiche " + b.registry + " ↗";
      el("fallback").hidden = !b.fallback;
      el("fallback").href = b.fallback || "";
    }
    el("official").href = b.url || b.site;
    el("evidence").hidden = !b.evidence || (b.registry && b.evidence === el("registry").href);
    el("evidence").href = b.evidence || "";
    el("sources").textContent = b.sources ? "Correspondances possibles · " + b.sources.replace(/ · $/,"") +
      (!b.audit && b.conflict==="true" ? ". Les liens diffèrent selon les sources. Vérifiez la procédure." : "") : "";
    el("compare").open = false;
    el("compare").hidden = !(b.checks || b.alternatives);
    el("alternatives").textContent = b.checks ? b.checks + (b.extra ? "\nAutres pages consultées\n" + b.extra : "") : ["Eraser · "+b.url, b.alternatives].join("\n");
    el("subject").textContent = "";
    el("body").textContent = "Chargement…";
    el("notice").textContent = "";
    el("copy").disabled = true;
    if(el("send")) el("send").disabled = true;
    dialog.showModal();
    dialog.scrollTop = 0;
    try {
      const response = await fetch("/apercu/"+encodeURIComponent(b.id));
      if(!response.ok) throw Error();
      const msg = await response.json();
      if(active !== b) return;
      el("subject").textContent = msg.Subject;
      el("body").textContent = msg.Body;
      el("copy").disabled = false;
      if(el("send")) el("send").disabled = !b.email || b.disabled==="true";
      else el("notice").textContent = "Remplacez les champs entre crochets avant d’utiliser ce texte.";
    } catch { if(active===b) el("body").textContent = "Aperçu indisponible."; }
  }
  el("copy").onclick = async () => {
    try {
      await navigator.clipboard.writeText(el("body").textContent);
      el("notice").textContent = "Texte copié.";
    } catch { el("notice").textContent = "Copie impossible. Sélectionnez le texte manuellement."; }
  };
  el("send")?.addEventListener("click",async () => {
    const b = active;
    const warning = b.status === "sent" ? "Une demande a déjà été envoyée. " : "";
    if (!confirm(warning+"Envoyer la demande affichée à "+b.email+" ?")) return;
    el("send").disabled = true;
    el("notice").textContent = "Envoi en cours…";
    try {
      await submitRequest("/api/send/"+encodeURIComponent(b.id),new URLSearchParams({modele:"gdpr"}));
      location.href = "/#suivi";
      location.reload();
    } catch {
      if(active===b) el("notice").textContent = "Envoi non confirmé. Consultez l’historique avant de réessayer.";
    }
  });
}

const editor = el("editInquiry");
if (editor) {
  let dirty = false;
  const overview = el("openOverview");
  overview.addEventListener("click", event => {
    if (!dirty || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    editor.requestSubmit(el("saveOverview"));
  });
  document.querySelectorAll(".draft-language a").forEach(link => {
    link.addEventListener("click", event => {
      if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      if (link.hasAttribute("aria-current")) {
        event.preventDefault();
      } else if (dirty) {
        event.preventDefault();
        editor.requestSubmit(el("switchLanguage"));
      }
    });
  });
  function warnIfChanged(event) {
    event.preventDefault();
    event.returnValue = true;
  }
  function markDirty() {
    dirty = true;
    overview.textContent = "Enregistrer et voir les 4 brouillons →";
    el("editState").textContent = "Modifications en attente. Changer de langue les enregistre sur cet appareil.";
    window.addEventListener("beforeunload", warnIfChanged);
  }
  editor.addEventListener("input", markDirty);
  el("signature").addEventListener("input", markDirty);
  editor.addEventListener("submit", () => window.removeEventListener("beforeunload", warnIfChanged));
}

const archiveForm = el("encryptedZIP");
if (archiveForm) {
  const {password, confirmation} = archiveForm.elements;
  archiveForm.addEventListener("input", () => {
    password.setCustomValidity(password.value && !password.value.trim() ? "Choisissez une phrase de passe." : "");
    confirmation.setCustomValidity(password.value === confirmation.value ? "" : "Les mots de passe doivent être identiques.");
  });
  archiveForm.addEventListener("submit", () => {
    // Clear the fields after the browser has captured the POST body.
    setTimeout(() => archiveForm.reset(), 0);
  });
}

const letter = el("caseLetter");
if (letter) {
  el("copyLetter").addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(letter.elements.body.value);
      el("letterState").textContent = "Texte copié.";
    } catch { el("letterState").textContent = "Copie impossible. Sélectionnez le texte manuellement."; }
  });
  letter.addEventListener("submit", event => {
    if (event.submitter?.value === "send" && !confirm("Envoyer ce courrier à " + letter.elements.to.value + " ?")) event.preventDefault();
  });
}
