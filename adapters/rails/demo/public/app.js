"use strict";
const LANES = ["rails", "rust", "go"];
const HOW = {
  rails: "Rails 8 authentication",
  rust: "verified the signed cookie with the exported key, then found the sessions row",
  go: "verified the signed cookie with the exported key, then found the sessions row",
};
const $ = (id) => document.getElementById(id);
const text = (id, value) => { $(id).textContent = value; };
let selected = "rails";

async function ask(lane) {
  const started = performance.now();
  try {
    // redirect: "manual" so a signed-out Rails (302) is not mistaken for an answer
    const res = await fetch(`/${lane}/whoami`, { headers: { accept: "application/json" }, redirect: "manual" });
    const body = res.ok ? await res.json() : null;
    return { lane, status: res.status, body, by: res.headers.get("x-laneshift-lane"), ms: Math.round(performance.now() - started) };
  } catch (error) {
    return { lane, status: 0, body: null, by: null, ms: Math.round(performance.now() - started) };
  }
}

function row(a) {
  const cells = document.querySelector(`[data-row="${a.lane}"]`).children;
  cells[1].textContent = a.body ? a.body.user.email : "nobody (signed out)";
  cells[2].textContent = a.status || "no answer";
  cells[3].textContent = `${a.ms} ms`;
}

function show(a) {
  const by = a.by || "nobody";
  for (const id of ["a-lane", "sb-lane"]) { $(id).className = `badge ${by}`; text(id, by); }
  text("a-runtime", a.body ? a.body.runtime : "");
  text("a-user", a.body ? a.body.user.email : "not signed in");
  text("a-id", a.body ? a.body.user.id : "-");
  text("a-how", a.body ? HOW[a.lane] : `answered ${a.status || "nothing"}`);
  text("a-header", a.by ? `X-Laneshift-Lane: ${a.by}` : "-");
  text("a-ms", `${a.ms} ms`);
  text("a-json", a.body ? JSON.stringify(a.body, null, 2) : "");
  if (!a.body) return;
  text("c-visits", a.body.visits);
  const last = a.body.last_write;
  text("c-last", last ? `by ${last.lane}, for ${last.by}` : "nothing yet: post a form");
  text("c-greeting", JSON.stringify(a.body.greeting));
}

async function select(lane) {
  selected = LANES.includes(lane) ? lane : "rails";
  for (const link of document.querySelectorAll("[data-lane]")) {
    if (link.dataset.lane === selected) link.setAttribute("aria-current", "true");
    else link.removeAttribute("aria-current");
  }
  for (const form of document.querySelectorAll("form[data-for]")) form.hidden = form.dataset.for !== selected;
  text("forge-out", "");
  history.replaceState(null, "", `/?lane=${selected}`);
  const answer = await ask(selected);
  if (answer.lane !== selected) return; // a later click won
  show(answer);
  row(answer);
}

for (const link of document.querySelectorAll("[data-lane]")) {
  link.addEventListener("click", (event) => { event.preventDefault(); select(link.dataset.lane); });
}
addEventListener("keydown", (event) => {
  if (!event.metaKey && !event.ctrlKey && !event.altKey && LANES[event.key - 1]) select(LANES[event.key - 1]);
});
$("forge").addEventListener("click", async () => {
  const lane = selected;
  const res = await fetch(`/${lane}/visit`, { method: "POST", redirect: "manual" });
  $("forge-out").className = res.status === 422 ? "ok" : "bad";
  text("forge-out", res.status === 422 ? `${lane} refused it (422). Nothing was written.` : `unexpected status ${res.status}`);
});

const query = new URLSearchParams(location.search);
if (query.get("wrote")) {
  $("wrote").hidden = false;
  text("wrote", `${query.get("lane")} accepted Rails' token and wrote to Rails.cache`);
}
select(query.get("lane"));
Promise.all(LANES.map(ask)).then((answers) => answers.forEach(row));
