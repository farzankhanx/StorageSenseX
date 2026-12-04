"use strict";
const TOKEN = new URLSearchParams(location.search).get("t") || "";
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

// ------------------------------------------------------------------ icons
const IC = {
  home: '<path d="M3 11l9-7 9 7"/><path d="M5 10v10h14V10"/>',
  disk: '<ellipse cx="12" cy="6" rx="8" ry="3"/><path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6"/><path d="M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3"/>',
  apps: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  ghost: '<path d="M5 21V10a7 7 0 0114 0v11l-2.5-2-2.3 2-2.2-2-2.2 2-2.3-2z"/><circle cx="9.5" cy="10" r="1"/><circle cx="14.5" cy="10" r="1"/>',
  broom: '<path d="M14 3l7 7"/><path d="M17.5 6.5L9 15"/><path d="M9 15l-6 2 2-6 4 4z"/><path d="M5 11l8 8"/>',
  bolt: '<path d="M13 2L4 14h7l-1 8 9-12h-7z"/>',
  chip: '<rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/>',
  gear: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.6 1.6 0 00.3 1.8l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.6 1.6 0 00-1.8-.3 1.6 1.6 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.6 1.6 0 00-1-1.5 1.6 1.6 0 00-1.8.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.6 1.6 0 00.3-1.8 1.6 1.6 0 00-1.5-1H3a2 2 0 110-4h.1a1.6 1.6 0 001.5-1 1.6 1.6 0 00-.3-1.8l-.1-.1a2 2 0 112.8-2.8l.1.1a1.6 1.6 0 001.8.3H9a1.6 1.6 0 001-1.5V3a2 2 0 114 0v.1a1.6 1.6 0 001 1.5 1.6 1.6 0 001.8-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.6 1.6 0 00-.3 1.8V9a1.6 1.6 0 001.5 1H21a2 2 0 110 4h-.1a1.6 1.6 0 00-1.5 1z"/>',
  spark: '<path d="M12 3v4M12 17v4M3 12h4M17 12h4M6 6l2.5 2.5M15.5 15.5L18 18M6 18l2.5-2.5M15.5 8.5L18 6"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
  shield: '<path d="M12 3l8 3v6c0 4.5-3.4 8.3-8 9-4.6-.7-8-4.5-8-9V6z"/><path d="M9 12l2 2 4-4"/>',
  scan: '<path d="M3 7V5a2 2 0 012-2h2M17 3h2a2 2 0 012 2v2M21 17v2a2 2 0 01-2 2h-2M7 21H5a2 2 0 01-2-2v-2"/><path d="M7 12h10"/>',
  up: '<path d="M12 19V5M5 12l7-7 7 7"/>',
  ext: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 01-1 1H5a1 1 0 01-1-1V7a1 1 0 011-1h5"/>',
  folder: '<path d="M3 7a2 2 0 012-2h4l2 2h8a2 2 0 012 2v8a2 2 0 01-2 2H5a2 2 0 01-2-2z"/>',
  file: '<path d="M14 3H7a2 2 0 00-2 2v14a2 2 0 002 2h10a2 2 0 002-2V8z"/><path d="M14 3v5h5"/>',
  lock: '<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 018 0v4"/>',
  warn: '<path d="M12 3l10 18H2z"/><path d="M12 10v5M12 18h.01"/>',
  power: '<path d="M12 3v9"/><path d="M6.4 6.4a8 8 0 1011.2 0"/>',
  trash: '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>',
  recycle: '<path d="M7 19H4l3-5M17 19h3l-3-5M12 4l-2 3.5M12 4l2 3.5"/><path d="M8 9L5.5 13.5M16 9l2.5 4.5M9 19h6"/>',
  check: '<path d="M5 12l5 5 9-10"/>',
  x: '<path d="M6 6l12 12M18 6L6 18"/>',
  eye: '<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
  refresh: '<path d="M20 11a8 8 0 10-2.3 6.1"/><path d="M20 4v7h-7"/>',
  ram: '<rect x="3" y="7" width="18" height="10" rx="1.5"/><path d="M7 7v10M11 7v10M15 7v10M3 13h18"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.5 3 14.5 0 18M12 3c-3 3.5-3 14.5 0 18"/>',
  wrench: '<path d="M14.7 6.3a4 4 0 00-5.4 5.4L3 18l3 3 6.3-6.3a4 4 0 005.4-5.4l-2.6 2.6-2.4-.6-.6-2.4z"/>',
  moon: '<path d="M20 14.5A8 8 0 019.5 4 8 8 0 1020 14.5z"/>',
  store: '<path d="M4 7h16l-1 13H5z"/><path d="M9 7a3 3 0 016 0"/>',
  code: '<path d="M8 8l-5 4 5 4M16 8l5 4-5 4M14 4l-4 16"/>',
  down: '<path d="M12 4v12M6 11l6 6 6-6M4 20h16"/>',
  dots: '<circle cx="5" cy="12" r="1.4"/><circle cx="12" cy="12" r="1.4"/><circle cx="19" cy="12" r="1.4"/>',
};
function icon(n, extra = "") { return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" ${extra}>${IC[n] || ""}</svg>`; }
function hydrateIcons(root = document) {
  $$("svg[data-i]", root).forEach(s => {
    const n = s.dataset.i; s.setAttribute("viewBox", "0 0 24 24"); s.setAttribute("fill", "none"); s.setAttribute("stroke", "currentColor");
    s.setAttribute("stroke-width", "1.9"); s.setAttribute("stroke-linecap", "round"); s.setAttribute("stroke-linejoin", "round"); s.innerHTML = IC[n] || ""; s.removeAttribute("data-i");
  });
}

// ------------------------------------------------------------------ helpers
function fmt(b) {
  if (b == null || b < 0) return "—";
  if (b < 1024) return b + " B";
  const u = ["KB", "MB", "GB", "TB"]; let i = -1;
  do { b /= 1024; i++; } while (b >= 1024 && i < u.length - 1);
  return (b >= 100 ? b.toFixed(0) : b >= 10 ? b.toFixed(1) : b.toFixed(2)) + " " + u[i];
}
const nfmt = n => (n ?? 0).toLocaleString("en-IN");
function dfmt(s) {
  if (!s) return "—";
  const d = new Date(s); if (isNaN(d) || d.getFullYear() < 1990) return "—";
  return d.toLocaleDateString("en-IN", { day: "2-digit", month: "short", year: "numeric" });
}
async function api(path, body) {
  const opt = { headers: { "X-Token": TOKEN } };
  if (body !== undefined) { opt.method = "POST"; opt.headers["Content-Type"] = "application/json"; opt.body = JSON.stringify(body); }
  const r = await fetch(path, opt);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || ("HTTP " + r.status));
  return j;
}
function toast(msg, bad) {
  const d = document.createElement("div"); d.className = bad ? "bad" : ""; d.textContent = msg; $("#toast").append(d);
  setTimeout(() => d.remove(), bad ? 6500 : 3500);
}
const sleep = ms => new Promise(r => setTimeout(r, ms));
const COLORS = ["#4f8cff", "#7c5cff", "#22c3d6", "#22c55e", "#f5a524", "#f04848", "#e879f9", "#94a3b8", "#fb923c", "#a3e635", "#38bdf8"];

function officialBadge(o, signer) {
  const t = signer ? ` title="Signed by: ${esc(signer)}"` : "";
  switch (o) {
    case "official": return `<span class="badge b-ok"${t}>${icon("check")}Official</span>`;
    case "unofficial": return `<span class="badge b-bad" title="No digital signature — could be cracked, portable or from a small developer">${icon("x")}Unofficial</span>`;
    case "suspicious": return `<span class="badge b-warn" title="Broken or untrusted signature — the file may have been modified">${icon("warn")}Suspicious</span>`;
    case "pending": return `<span class="badge b-mut"><span class="spin" style="width:10px;height:10px;border-width:2px"></span>Checking</span>`;
    default: return `<span class="badge b-mut" title="Executable not found, so it could not be checked">Unknown</span>`;
  }
}

// ------------------------------------------------------------------ modal / job
function modal(html) { $("#modal").innerHTML = html; hydrateIcons($("#modal")); $("#ov").classList.add("on"); }
function closeModal() { $("#ov").classList.remove("on"); }
$("#ov").addEventListener("mousedown", e => { if (e.target.id === "ov" && !$("#ov").dataset.lock) closeModal(); });

function confirmBox({ title, html, okText = "Yes, continue", danger = false, requireTick = "" }) {
  return new Promise(res => {
    modal(`<div class="mh">${danger ? `<span style="color:var(--bad)">${icon("warn", 'style="width:22px;height:22px"')}</span>` : ""}<h2>${esc(title)}</h2></div>
      <div class="mb">${html}${requireTick ? `<label class="row mt" style="cursor:pointer"><input type="checkbox" class="cb" id="mTick"> <span>${esc(requireTick)}</span></label>` : ""}</div>
      <div class="mf"><button class="btn ghost" id="mNo">Cancel</button><button class="btn ${danger ? "solidred" : "pri"}" id="mYes" ${requireTick ? "disabled" : ""}>${esc(okText)}</button></div>`);
    if (requireTick) $("#mTick").onchange = e => $("#mYes").disabled = !e.target.checked;
    $("#mNo").onclick = () => { closeModal(); res(false); };
    $("#mYes").onclick = () => { closeModal(); res(true); };
  });
}

async function runJob(startPromise, onDone) {
  let job;
  try { job = await startPromise; } catch (e) { toast(e.message, true); return; }
  $("#ov").dataset.lock = "1";
  modal(`<div class="mh"><div class="spin" id="jSpin"></div><h2 id="jTitle">${esc(job.title)}</h2></div>
    <div class="mb"><div class="log" id="jLog">Starting…</div></div>
    <div class="mf"><span class="muted sp" id="jState">Running — please keep this window open</span><button class="btn pri" id="jClose" disabled>Close</button></div>`);
  let last = -1;
  while (true) {
    await sleep(700);
    let j; try { j = await api("/api/job?id=" + job.id); } catch (e) { continue; }
    if (j.log && j.log.length !== last) { last = j.log.length; const L = $("#jLog"); if (L) { L.textContent = j.log.join("\n"); L.scrollTop = L.scrollHeight; } }
    if (j.done) {
      const sp = $("#jSpin"); if (sp) sp.outerHTML = j.ok ? `<span style="color:var(--ok)">${icon("check", 'style="width:22px;height:22px"')}</span>` : `<span style="color:var(--warn)">${icon("warn", 'style="width:22px;height:22px"')}</span>`;
      $("#jState").textContent = j.ok ? "Done ✔" : "Not fully completed — see the log";
      const c = $("#jClose"); c.disabled = false; c.onclick = () => { delete $("#ov").dataset.lock; closeModal(); };
      delete $("#ov").dataset.lock;
      if (onDone) onDone(j);
      return j;
    }
  }
}

// delete flow shared by storage / leftovers
async function deleteFlow(paths, mode, totalBytes, after) {
  if (!paths.length) return;
  const list = `<div class="plist">${paths.slice(0, 60).map(esc).join("<br>")}${paths.length > 60 ? `<br>… and ${paths.length - 60} more` : ""}</div>`;
  const size = totalBytes ? ` (${fmt(totalBytes)})` : "";
  let ok;
  if (mode === "recycle") ok = await confirmBox({ title: `Move ${paths.length} item(s) to the Recycle Bin?${size}`, html: list + `<p class="muted">You can restore them from the Recycle Bin if needed. (Very large items that do not fit in the Recycle Bin are deleted directly by Windows.)</p>`, okText: "Move to Recycle Bin" });
  else if (mode === "permanent") ok = await confirmBox({ title: `Delete ${paths.length} item(s) PERMANENTLY?${size}`, html: list + `<p class="muted">This skips the Recycle Bin — it cannot be undone.</p>`, okText: "Permanent delete", danger: true });
  else ok = await confirmBox({ title: `FORCE DELETE — ${paths.length} item${size}`, danger: true, okText: "Force Delete",
    html: list + `<div class="banner red mt">${icon("warn")}<div>Force mode: running programs will be <b>closed</b>, ownership will be taken and the files will be deleted no matter what. Locked files are removed after a restart. <b>This cannot be undone.</b></div></div>`,
    requireTick: "I understand this cannot be undone" });
  if (!ok) return;
  await runJob(api("/api/delete", { paths, mode }), after);
}

// ------------------------------------------------------------------ selection bar
const sel = { kind: null, map: new Map() };
function selClear() { sel.map.clear(); renderSelbar(); }
function selToggle(kind, path, size, on) {
  if (sel.kind !== kind) { sel.map.clear(); sel.kind = kind; }
  if (on) sel.map.set(path, size || 0); else sel.map.delete(path);
  renderSelbar();
}
function renderSelbar() {
  const b = $("#selbar");
  if (!sel.map.size) { b.classList.remove("on"); return; }
  let tot = 0; sel.map.forEach(v => tot += Math.max(0, v));
  b.innerHTML = `<b>${sel.map.size} selected</b><span class="muted">· ${fmt(tot)}</span><span class="sp"></span>
    <button class="btn sm ghost" id="sbClear">Clear</button>
    <button class="btn sm" id="sbOpen">${icon("ext")}Explorer</button>
    <button class="btn sm" id="sbRec">${icon("recycle")}Recycle Bin</button>
    <button class="btn sm red" id="sbPerm">${icon("trash")}Permanent Delete</button>
    <button class="btn sm solidred" id="sbForce">${icon("bolt")}Force Delete</button>`;
  b.classList.add("on");
  const paths = [...sel.map.keys()];
  const after = () => { selClear(); if (sel.kind === "storage") { loadDir(cur.path); } else if (sel.kind === "top") { loadTop(); } else if (sel.kind === "left") { loadLeft(); } };
  $("#sbClear").onclick = selClear;
  $("#sbOpen").onclick = () => api("/api/open", { path: paths[0] });
  $("#sbRec").onclick = () => deleteFlow(paths, "recycle", tot, after);
  $("#sbPerm").onclick = () => deleteFlow(paths, "permanent", tot, after);
  $("#sbForce").onclick = () => deleteFlow(paths, "force", tot, after);
}

// ------------------------------------------------------------------ router
const PAGES = {
  dash: ["Dashboard", "Your PC storage and health at a glance", loadDash],
  storage: ["Storage Explorer", "Folder by folder, file by file — see what takes up space", initStorage],
  apps: ["Installed Apps", "Visible, hidden and unregistered apps — all in one place", loadApps],
  left: ["Leftover Folders", "Folders left behind by old apps that waste space", loadLeft],
  clean: ["Cleaner", "Clean cache, temp files, update files and junk", loadClean],
  speed: ["Startup & Speed", "Tools to speed up your PC", loadSpeed],
  drivers: ["Drivers", "Hardware drivers — official or not (locked, view only)", loadDrivers],
  settings: ["Settings", "Expert Mode, language and app info", loadSettings],
  about: ["About", "StorageSense X — free & open source", loadAbout],
};
let curPage = "";
function go(p) {
  if (!PAGES[p]) p = "dash";
  curPage = p;
  $$("#nav button").forEach(b => b.classList.toggle("on", b.dataset.p === p));
  $$(".page").forEach(s => s.classList.toggle("on", s.id === "p-" + p));
  $("#title").textContent = PAGES[p][0]; $("#subtitle").textContent = PAGES[p][1];
  $("#topActs").innerHTML = ""; $("#drawer").classList.remove("on");
  if (!["storage", "left"].includes(p)) selClear();
  PAGES[p][2]();
}
$$("#nav button").forEach(b => b.onclick = () => go(b.dataset.p));

// ------------------------------------------------------------------ links (opened in the default browser)
const LINKS = {
  site: "https://farzankhan.com",
  github: "https://github.com/farzankhanx",
  repo: "https://github.com/farzankhanx/StorageSenseX",
  releases: "https://github.com/farzankhanx/StorageSenseX/releases/latest",
  issues: "https://github.com/farzankhanx/StorageSenseX/issues",
};
document.addEventListener("click", e => {
  const el = e.target.closest("[data-url]"); if (!el) return;
  e.preventDefault();
  const u = LINKS[el.dataset.url]; if (u) api("/api/url", { url: u }).catch(err => toast(err.message, true));
});
function loadAbout() {
  topActs("");
  if (INFO) $("#verBadge").textContent = "v" + INFO.version;
  else loadInfo().then(i => $("#verBadge").textContent = "v" + i.version).catch(() => { });
  $("#ghName").textContent = LINKS.github.replace("https://", "");
}
function topActs(html) { $("#topActs").innerHTML = html; hydrateIcons($("#topActs")); }

// ------------------------------------------------------------------ dashboard
let INFO = null;
function donut(used, total, size = 96) {
  const r = 38, c = 2 * Math.PI * r, p = total ? used / total : 0;
  const col = p > .9 ? "#f04848" : p > .75 ? "#f5a524" : "url(#dg)";
  return `<svg class="donut" viewBox="0 0 96 96" width="${size}" height="${size}"><defs><linearGradient id="dg" x1="0" x2="1"><stop offset="0" stop-color="#4f8cff"/><stop offset="1" stop-color="#7c5cff"/></linearGradient></defs>
    <circle cx="48" cy="48" r="${r}" fill="none" stroke="#1b2337" stroke-width="11"/>
    <circle cx="48" cy="48" r="${r}" fill="none" stroke="${col}" stroke-width="11" stroke-linecap="round" stroke-dasharray="${c * p} ${c}" transform="rotate(-90 48 48)"/>
    <text x="48" y="46" text-anchor="middle" fill="#e7ebf3" font-size="17" font-weight="700">${Math.round(p * 100)}%</text>
    <text x="48" y="62" text-anchor="middle" fill="#8a94a9" font-size="10">used</text></svg>`;
}
async function loadInfo() { INFO = await api("/api/info"); return INFO; }
window.SSX_API = (u, b) => api(u, b);
async function loadDash() {
  topActs(`<button class="btn" id="dRef"><svg data-i="refresh"></svg>Refresh</button>`);
  $("#dRef").onclick = loadDash;
  const info = await loadInfo().catch(e => (toast(e.message, true), null)); if (!info) return;
  const s = info.sys;
  let tot = 0, free = 0; info.drives.forEach(d => { tot += d.total; free += d.free; });
  $("#dashTiles").innerHTML = [
    ["Total storage", fmt(tot), info.drives.length + " drive", "#4f8cff"],
    ["Used", fmt(tot - free), Math.round((tot - free) / Math.max(tot, 1) * 100) + "% used", "#7c5cff"],
    ["Free", fmt(free), "across all drives", "#22c55e"],
    ["RAM use", s.ramLoad + "%", fmt(s.ramTotal - s.ramFree) + " / " + fmt(s.ramTotal), "#f5a524"],
  ].map(t => `<div class="tile"><div class="k"><i style="background:${t[3]}"></i>${t[0]}</div><div class="v">${t[1]}</div><div class="s">${t[2]}</div></div>`).join("");
  $("#drives").innerHTML = info.drives.map(d => `<div class="card drive tile click" data-root="${esc(d.root)}" style="padding:14px">${donut(d.total - d.free, d.total)}
      <div style="min-width:0"><h4>${esc(d.label || "Local Disk")} <span class="muted" style="font-weight:400">(${esc(d.root.replace("\\", ""))})</span></h4>
      <div class="muted" style="font-size:12px;margin:2px 0 8px">${esc(d.type)} · ${esc(d.fs)}</div>
      <div class="kv"><span>Used</span><b>${fmt(d.total - d.free)}</b><span>Free</span><b style="color:${d.free / d.total < .1 ? "var(--bad)" : "var(--ok)"}">${fmt(d.free)}</b><span>Total</span><span style="color:var(--text)">${fmt(d.total)}</span></div></div></div>`).join("");
  $$("#drives [data-root]").forEach(el => el.onclick = () => { go("storage"); $("#scanPath").value = el.dataset.root; startScan(); });
  $("#sys").innerHTML = `<span>Model</span><span>${esc((s.maker || "") + " " + (s.model || ""))}</span><span>Windows</span><span>${esc(s.os)} (build ${esc(s.build)})</span>
    <span>CPU</span><span>${esc(s.cpu)}</span><span>RAM</span><span>${fmt(s.ramTotal)}</span><span>User</span><span>${esc(s.user)} @ ${esc(s.host)}</span>
    <span>Uptime</span><span>${(s.uptimeHours / 24 >= 1 ? Math.floor(s.uptimeHours / 24) + (Math.floor(s.uptimeHours / 24) === 1 ? " day " : " days ") : "") + Math.round(s.uptimeHours % 24) + " h"}</span>
    <span>Admin</span><span>${info.admin ? '<span class="badge b-ok">Yes — full access</span>' : '<span class="badge b-bad">No — right-click → Run as administrator</span>'}</span>`;
  $("#foot").innerHTML = info.admin ? `<span class="dot"></span>Administrator mode · v${esc(info.version)}` : `<span class="dot" style="background:var(--bad)"></span>Not admin — some features disabled`;
  api("/api/quickwins").then(q => {
    const rows = [
      ["Temporary files", "Junk sitting in temp folders", q.temp, "broom", () => go("clean")],
      ["Recycle Bin", "Deleted files still taking up space", q.recycle, "recycle", () => go("clean")],
      ["Windows Update cache", "Files of already-installed updates", q.wuCache, "refresh", () => go("clean")],
      ["Hibernation file", "hiberfil.sys — not needed if you use Sleep", q.hiberfil, "moon", () => go("speed")],
      ["Previous Windows", "Windows.old (left after an upgrade)", q.windowsOld, "disk", () => go("clean")],
    ].filter(r => r[2] > 0);
    $("#qw").innerHTML = rows.length ? rows.map((r, i) => `<div class="qw"><div class="ic">${icon(r[3])}</div><div class="sp"><b>${r[0]}</b><small>${r[1]}</small></div><div class="sz">${fmt(r[2])}</div><button class="btn sm" data-q="${i}">Fix</button></div>`).join("")
      : `<div class="empty">All clean 👌</div>`;
    $$("#qw [data-q]").forEach(b => b.onclick = rows[+b.dataset.q][4]);
  }).catch(() => { });
}

// ------------------------------------------------------------------ storage
const cur = { path: "", scanning: false, tab: "exp", sortKey: "size", sortDir: -1 };
function initStorage() {
  topActs("");
  if (!INFO) loadInfo().then(drawDriveChips); else drawDriveChips();
  if (cur.path) loadDir(cur.path);
  else { $("#dirTbl").innerHTML = `<div class="empty">${icon("disk")}<br>Pick a drive above (or type a folder path) and press <b>Scan</b>.<br><span class="dim">After the scan you will see every folder's size — drill down to individual files.</span></div>`; pollScan(true); }
}
function drawDriveChips() {
  $("#driveChips").innerHTML = (INFO?.drives || []).map(d => `<button class="chip" data-r="${esc(d.root)}">${icon("disk", 'style="width:13px"')}${esc(d.root.replace("\\", ""))} <span class="n">${fmt(d.total - d.free)}</span></button>`).join("");
  $$("#driveChips [data-r]").forEach(b => b.onclick = () => { $("#scanPath").value = b.dataset.r; startScan(); });
  if (!$("#scanPath").value && INFO?.drives?.length) $("#scanPath").value = INFO.drives[0].root;
}
$("#btnScan").onclick = () => startScan();
$("#scanPath").addEventListener("keydown", e => { if (e.key === "Enter") startScan(); });
$("#btnStop").onclick = () => api("/api/scan/stop", {});
$("#btnUp").onclick = () => { if (cur.parent) loadDir(cur.parent); };
$("#btnOpenDir").onclick = () => cur.path && api("/api/open", { path: cur.path });
$$("#stTabs button").forEach(b => b.onclick = () => {
  cur.tab = b.dataset.t; $$("#stTabs button").forEach(x => x.classList.toggle("on", x === b));
  ["exp", "top", "types"].forEach(t => $("#st-" + t).hidden = t !== cur.tab);
  selClear();
  if (cur.tab === "top") loadTop(); else if (cur.tab === "types") loadTypes(); else if (cur.path) loadDir(cur.path);
});
async function startScan() {
  const p = $("#scanPath").value.trim(); if (!p) return;
  try { await api("/api/scan/start", { path: p }); } catch (e) { toast(e.message, true); return; }
  cur.path = ""; loadDir(p.length === 2 && p[1] === ":" ? p + "\\" : p);
  pollScan();
}
async function pollScan(once) {
  while (true) {
    let s; try { s = await api("/api/scan/status"); } catch { return; }
    const pr = $("#scanProg");
    if (s.running) {
      pr.hidden = false; $("#btnStop").hidden = false; $("#btnScan").disabled = true;
      pr.innerHTML = `<div class="prog"><div class="spin"></div><div><b>Scanning:</b> <span class="mono">${esc(s.root)}</span><div class="muted">${nfmt(s.files)} files · ${nfmt(s.dirs)} folders · ${fmt(s.bytes)} · ${s.elapsed.toFixed(0)}s</div></div><div class="indet"></div></div>`;
      cur.scanning = true;
    } else {
      $("#btnStop").hidden = true; $("#btnScan").disabled = false;
      if (s.done) {
        pr.hidden = false;
        pr.innerHTML = `<div class="prog" style="border-color:#1c4a30;background:#0d1d16">${icon("check", 'style="width:18px;color:var(--ok)"')}<div><b>Scan complete:</b> <span class="mono">${esc(s.root)}</span> — ${fmt(s.bytes)} · ${nfmt(s.files)} files · ${nfmt(s.dirs)} folders · ${s.elapsed.toFixed(1)}s${s.denied ? ` <span class="muted">(${nfmt(s.denied)} folders access denied)</span>` : ""}${s.err ? ` <span class="badge b-warn">${esc(s.err)}</span>` : ""}</div></div>`;
        if (!cur.path && s.root) { $("#scanPath").value = s.root; }
        if (cur.scanning) { cur.scanning = false; if (cur.tab === "exp") loadDir(cur.path || s.root); else if (cur.tab === "top") loadTop(); else loadTypes(); }
        else if (!cur.path && s.root) loadDir(s.root);
      }
      return;
    }
    if (once && !s.running) return;
    await sleep(900);
  }
}
async function loadDir(p) {
  let d; try { d = await api("/api/scan/dir?path=" + encodeURIComponent(p)); } catch (e) { toast(e.message, true); return; }
  cur.path = d.path; cur.parent = d.parent; selClear();
  // crumbs
  const sepc = d.path.includes("\\") ? "\\" : "/";
  const parts = d.path.split(sepc).filter(Boolean);
  let acc = d.path.startsWith("/") ? "" : "";
  $("#crumbs").innerHTML = parts.map((x, i) => {
    acc = i === 0 ? (sepc === "\\" ? x + "\\" : "/" + x) : (acc.endsWith(sepc) ? acc + x : acc + sepc + x);
    return `<button data-p="${esc(acc)}">${esc(x)}</button>`;
  }).join(`<span class="s">›</span>`) || `<button data-p="/">/</button>`;
  $$("#crumbs [data-p]").forEach(b => b.onclick = () => loadDir(b.dataset.p));
  $("#btnUp").disabled = !d.parent;
  $("#dirInfo").innerHTML = `${nfmt(d.items.length)} items · <b style="color:var(--text)">${fmt(d.total)}</b>${d.scanned ? "" : ' <span class="badge b-mut" title="Scan this drive/folder to see folder sizes">Scan to see folder sizes</span>'}${d.locked ? ` <span class="badge b-warn">${icon("lock")}protected</span>` : ""}`;
  const max = Math.max(1, ...d.items.map(i => i.size));
  const rows = d.items.map((it, idx) => {
    const pct = d.total > 0 && it.size > 0 ? it.size / d.total * 100 : 0;
    const lock = it.locked ? `<span title="${esc(it.locked)}">${icon("lock", 'class="lockic"')}</span>` : "";
    return `<tr data-i="${idx}">
      <td style="width:34px"><input type="checkbox" class="cb" ${it.locked ? "disabled" : ""}></td>
      <td><div class="nm"><div class="ico ${it.isDir ? "folder" : "file"}">${icon(it.isDir ? "folder" : "file")}</div><div class="t">${it.isDir ? `<a class="lnk" data-open="1"><b>${esc(it.name)}</b></a>` : `<b>${esc(it.name)}</b>`}<small>${it.isDir ? (it.files ? nfmt(it.files) + " files" : it.link ? "shortcut / junction" : "folder") : esc(it.cat)} ${lock}</small></div></div></td>
      <td class="num"><div class="sizecell"><b>${it.size >= 0 ? fmt(it.size) : '<span class="dim">—</span>'}</b><div class="bar"><i style="width:${it.size > 0 ? it.size / max * 100 : 0}%"></i></div></div></td>
      <td class="num muted">${pct ? pct.toFixed(1) + "%" : ""}</td>
      <td class="num muted">${dfmt(it.mod)}</td>
      <td class="num" style="width:40px"><button class="btn sm ghost" data-ex="1" title="Show in Explorer">${icon("ext")}</button></td></tr>`;
  }).join("");
  $("#dirTbl").innerHTML = d.items.length ? `<table class="tbl"><thead><tr><th></th><th>Name</th><th class="num">Size</th><th class="num">% folder</th><th class="num">Modified</th><th></th></tr></thead><tbody>${rows}</tbody></table>` : `<div class="empty">${icon("folder")}<br>This folder is empty</div>`;
  $$("#dirTbl tr[data-i]").forEach(tr => {
    const it = d.items[+tr.dataset.i];
    const cb = $("input", tr);
    cb.onchange = () => { tr.classList.toggle("sel", cb.checked); selToggle("storage", it.path, it.size, cb.checked); };
    const o = $("[data-open]", tr); if (o) o.onclick = () => loadDir(it.path);
    if (it.isDir) tr.ondblclick = e => { if (e.target.tagName !== "INPUT") loadDir(it.path); };
    $("[data-ex]", tr).onclick = () => api("/api/open", { path: it.path });
  });
}
async function loadTop() {
  const t = await api("/api/scan/top").catch(() => []);
  if (!t.length) { $("#topTbl").innerHTML = `<div class="empty">${icon("scan")}<br>Scan a drive first</div>`; return; }
  const max = t[0].size;
  $("#topTbl").innerHTML = `<table class="tbl"><thead><tr><th></th><th>File</th><th class="num">Size</th><th class="num">Modified</th><th></th></tr></thead><tbody>${t.map((f, i) => `<tr data-i="${i}">
    <td style="width:34px"><input type="checkbox" class="cb"></td>
    <td><div class="nm"><div class="ico file">${icon("file")}</div><div class="t"><b>${esc(f.name)}</b><small class="mono">${esc(f.path)}</small></div></div></td>
    <td class="num"><div class="sizecell"><b>${fmt(f.size)}</b><div class="bar"><i style="width:${f.size / max * 100}%"></i></div></div></td>
    <td class="num muted">${dfmt(f.mod)}</td><td class="num"><button class="btn sm ghost" data-ex>${icon("ext")}</button></td></tr>`).join("")}</tbody></table>`;
  $$("#topTbl tr[data-i]").forEach(tr => {
    const f = t[+tr.dataset.i], cb = $("input", tr);
    cb.onchange = () => { tr.classList.toggle("sel", cb.checked); selToggle("top", f.path, f.size, cb.checked); };
    $("[data-ex]", tr).onclick = () => api("/api/open", { path: f.path });
  });
}
async function loadTypes() {
  const t = await api("/api/scan/types").catch(() => null);
  if (!t || !t.cats || !t.cats.length) { $("#st-types").innerHTML = `<div class="card empty">${icon("scan")}<br>Scan a drive first</div>`; return; }
  const tot = t.cats.reduce((a, c) => a + c.size, 0) || 1;
  $("#st-types").innerHTML = `<div class="card"><h3>Space used by file type<span class="r">${fmt(tot)} total</span></h3>
    <div class="catbar">${t.cats.map((c, i) => `<i style="width:${c.size / tot * 100}%;background:${COLORS[i % COLORS.length]}" title="${esc(c.cat)}"></i>`).join("")}</div>
    <div class="legend">${t.cats.map((c, i) => `<span><i style="background:${COLORS[i % COLORS.length]}"></i>${esc(c.cat)} <b>${fmt(c.size)}</b> <span class="muted">(${nfmt(c.count)})</span></span>`).join("")}</div></div>
    <div class="tblwrap mt"><table class="tbl"><thead><tr><th>Extension</th><th>Type</th><th class="num">Files</th><th class="num">Size</th></tr></thead><tbody>
    ${t.exts.map(e => `<tr><td class="mono">${esc(e.ext || "(no ext)")}</td><td class="muted">${esc(e.cat)}</td><td class="num">${nfmt(e.count)}</td><td class="num"><div class="sizecell"><b>${fmt(e.size)}</b><div class="bar"><i style="width:${e.size / t.exts[0].size * 100}%"></i></div></div></td></tr>`).join("")}</tbody></table></div>`;
}

// ------------------------------------------------------------------ apps
const AF = { filter: "all", q: "", sort: "size", data: null, polling: false };
const APP_FILTERS = [
  ["all", "All"], ["official", "Official"], ["unofficial", "Unofficial"], ["suspicious", "Suspicious"], ["hidden", "Hidden in Settings"],
  ["unreg", "Unregistered"], ["store", "Store apps"], ["locked", "Essential (locked)"],
];
function appMatch(a, f) {
  switch (f) {
    case "official": return a.official === "official";
    case "unofficial": return a.official === "unofficial";
    case "suspicious": return a.official === "suspicious";
    case "hidden": return a.hidden;
    case "unreg": return a.source === "Unregistered";
    case "store": return a.source === "Store";
    case "locked": return a.essential;
    default: return true;
  }
}
$("#appQ").oninput = e => { AF.q = e.target.value.toLowerCase(); renderApps(); };
$("#appSort").onchange = e => { AF.sort = e.target.value; renderApps(); };
async function loadApps(force) {
  topActs(`<button class="btn" id="aRef"><svg data-i="refresh"></svg>Refresh</button>`);
  $("#aRef").onclick = () => loadApps(true);
  if (force || !AF.data) { try { AF.data = await api("/api/apps" + (force || !AF.data ? "?refresh=1" : "")); } catch (e) { toast(e.message, true); return; } }
  renderApps();
  if (!AF.polling) pollApps();
}
async function pollApps() {
  AF.polling = true;
  while (true) {
    await sleep(1200);
    try { AF.data = await api("/api/apps"); } catch { break; }
    if (curPage === "apps") renderApps();
    if (!AF.data.loading) break;
  }
  AF.polling = false;
  if (curPage === "apps") renderApps();
}
function renderApps() {
  const d = AF.data; if (!d) return;
  const apps = d.apps || [];
  const cnt = f => apps.filter(a => appMatch(a, f)).length;
  const sum = f => apps.filter(a => appMatch(a, f)).reduce((s, a) => s + (a.size || 0), 0);
  $("#cntApps").hidden = !apps.length; $("#cntApps").textContent = apps.length;
  const tiles = [["all", "Total apps", apps.length, fmt(d.total) + " total", "#4f8cff"], ["official", "Official", cnt("official"), "valid digital signature", "#22c55e"],
  ["unofficial", "Unofficial", cnt("unofficial"), fmt(sum("unofficial")) + " · no signature", "#f04848"], ["hidden", "Hidden in Settings", cnt("hidden"), cnt("unreg") + " unregistered", "#b48cff"]];
  $("#appTiles").innerHTML = tiles.map(t => `<div class="tile click ${AF.filter === t[0] ? "on" : ""}" data-f="${t[0]}"><div class="k"><i style="background:${t[4]}"></i>${t[1]}</div><div class="v">${nfmt(t[2])}</div><div class="s">${t[3]}</div></div>`).join("");
  $$("#appTiles [data-f]").forEach(el => el.onclick = () => { AF.filter = el.dataset.f; renderApps(); });
  $("#appChips").innerHTML = APP_FILTERS.map(([k, l]) => `<button class="chip ${AF.filter === k ? "on" : ""}" data-f="${k}">${l}<span class="n">${cnt(k)}</span></button>`).join("");
  $$("#appChips [data-f]").forEach(el => el.onclick = () => { AF.filter = el.dataset.f; renderApps(); });
  const st = $("#appStage");
  st.hidden = !d.loading; if (d.loading) st.innerHTML = `<div class="prog"><div class="spin"></div><div>${esc(d.stage || "Loading…")}</div><div class="indet"></div></div>`;

  let list = apps.filter(a => appMatch(a, AF.filter) && (!AF.q || (a.name + " " + a.publisher + " " + a.installLocation).toLowerCase().includes(AF.q)));
  if (AF.sort === "name") list.sort((a, b) => a.name.localeCompare(b.name));
  else if (AF.sort === "date") list.sort((a, b) => (b.installDate || "").localeCompare(a.installDate || ""));
  else list.sort((a, b) => (b.size || 0) - (a.size || 0));
  const max = Math.max(1, ...list.map(a => a.size || 0));
  if (!list.length) { $("#appTbl").innerHTML = `<div class="empty">${d.loading ? "Loading apps…" : "Nothing found"}</div>`; return; }
  $("#appTbl").innerHTML = `<table class="tbl apps"><thead><tr><th>App</th><th>Version</th><th class="num">Size</th><th class="num">Installed</th><th>Official?</th><th>Tags</th><th class="num">Actions</th></tr></thead><tbody>${list.map(a => {
    const letter = (a.name.match(/[A-Za-z0-9]/) || ["?"])[0].toUpperCase();
    const hue = [...a.name].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7);
    const tags = [
      a.hidden ? `<span class="badge b-hid" title="${esc(a.hiddenWhy)}">${icon("eye")}Hidden</span>` : "",
      a.source === "Unregistered" ? `<span class="badge b-hid" title="${esc(a.hiddenWhy)}">Unregistered</span>` : "",
      a.source === "Store" ? `<span class="badge b-cyan">${icon("store")}Store</span>` : "",
      a.essential ? `<span class="badge b-warn" title="${esc(a.essentialWhy)}">${icon("lock")}Essential</span>` : "",
    ].join(" ");
    return `<tr data-id="${esc(a.id)}">
      <td><div class="nm"><div class="ico" style="background:hsl(${hue} 45% 18%);color:hsl(${hue} 80% 72%)">${letter}</div><div class="t"><a class="lnk" data-d><b>${esc(a.name)}</b></a><small>${esc(a.publisher || "Unknown publisher")}</small></div></div></td>
      <td class="muted" style="max-width:110px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${esc(a.version)}">${esc(a.version || "—")}</td>
      <td class="num"><div class="sizecell"><b title="${a.sizeSource === "folder" ? "Actual folder size" : a.sizeSource === "registry" ? "Registry estimate" : ""}">${a.size ? fmt(a.size) : '<span class="dim">—</span>'}</b><div class="bar"><i style="width:${(a.size || 0) / max * 100}%"></i></div></div></td>
      <td class="num muted">${esc(a.installDate || "—")}</td>
      <td>${officialBadge(a.official, a.signer)}</td>
      <td>${tags}</td>
      <td class="num" style="white-space:nowrap">${a.locked ? `<span class="badge b-mut" title="${esc(a.essentialWhy)}">${icon("lock")}Locked</span>` :
        `${a.source !== "Unregistered" ? `<button class="btn sm" data-u title="Run the app's own uninstaller">${icon("trash")}</button> ` : ""}<button class="btn sm red" data-f title="Force Remove — no matter what">${icon("bolt")}Force</button>`} <button class="btn sm ghost" data-d title="Details">${icon("dots")}</button></td></tr>`;
  }).join("")}</tbody></table>`;
  $$("#appTbl tr[data-id]").forEach(tr => {
    const a = list.find(x => x.id === tr.dataset.id);
    $$("[data-d]", tr).forEach(b => b.onclick = () => appDrawer(a));
    const u = $("[data-u]", tr); if (u) u.onclick = () => uninstall(a, "normal");
    const f = $("[data-f]", tr); if (f) f.onclick = () => uninstall(a, "force");
  });
}
function appDrawer(a) {
  const exp = {
    official: `The app's main file has a <b>valid digital signature</b>${a.signer ? ` — signed by <b>${esc(a.signer)}</b>` : ""}. This means it is original software from the real publisher and the file has not been modified.`,
    unofficial: `The main file has <b>no digital signature</b>. That does not always mean malware — small developers, open-source tools and portable apps are often unsigned — but <b>cracked or modified software</b> also falls into this group. If you do not remember installing it, consider removing it.`,
    suspicious: `The file is signed but the signature is <b>not valid</b> (broken, expired or untrusted). The file may have been modified. If you do not recognise this app, removing it is safer.`,
    unknown: `The app's executable was not found, so the signature could not be checked.`, pending: `Checking…`,
  }[a.official] || "";
  const kv = [["Publisher", a.publisher], ["Version", a.version], ["Size", a.size ? fmt(a.size) + (a.sizeSource === "folder" ? " (actual folder size)" : " (registry estimate)") : "—"],
  ["Installed", a.installDate], ["Last change", a.lastUsed], ["Source", a.source], ["Installed for", a.scope], ["Arch", a.arch], ["Folder", a.installLocation], ["Main file", a.exe],
  ["Signature", a.sigStatus + (a.signer ? " — " + a.signer : "")], ["Registry", a.regKey], ["Uninstall cmd", a.uninstall], ["Silent cmd", a.quietUninstall], ["MSI", a.msiGuid], ["Package", a.packageFullName]]
    .filter(x => x[1]).map(x => `<span>${x[0]}</span><span class="${["Folder", "Main file", "Registry", "Uninstall cmd", "Silent cmd", "Package"].includes(x[0]) ? "mono" : ""}">${esc(x[1])}</span>`).join("");
  const dr = $("#drawer");
  dr.innerHTML = `<div class="dh"><div class="ico" style="width:40px;height:40px;background:#1b2a4a;color:#9fc0ff">${icon("apps")}</div><div style="min-width:0"><h2 style="margin:0;font-size:16px">${esc(a.name)}</h2><div class="row" style="gap:6px;margin-top:4px">${officialBadge(a.official, a.signer)}${a.hidden ? `<span class="badge b-hid">Hidden in Settings</span>` : ""}${a.essential ? `<span class="badge b-warn">${icon("lock")}Essential</span>` : ""}</div></div><span class="sp"></span><button class="btn ghost sm" id="dX">${icon("x")}</button></div>
    <div class="db">
      <div class="banner ${a.official === "official" ? "" : a.official === "unofficial" ? "red" : "warn"}">${icon(a.official === "official" ? "shield" : "warn")}<div>${exp}</div></div>
      ${a.hidden ? `<div class="banner mt" style="background:#1a1430;border-color:#3d2f63;color:#dccbff">${icon("eye")}<div><b>Why it is hidden in Settings:</b> ${esc(a.hiddenWhy)}</div></div>` : ""}
      ${a.essential ? `<div class="banner warn mt">${icon("lock")}<div><b>Essential component:</b> ${esc(a.essentialWhy)}${a.locked ? " — cannot be deleted without Expert Mode." : ""}</div></div>` : ""}
      <div class="kv mt">${kv}</div>
    </div>
    <div class="df">${a.installLocation ? `<button class="btn" id="dOpen">${icon("ext")}Open folder</button>` : ""}<span class="sp"></span>
      ${a.locked ? `<span class="badge b-mut">${icon("lock")}Locked</span>` : `${a.source !== "Unregistered" ? `<button class="btn" id="dUn">Uninstall</button>` : ""}<button class="btn solidred" id="dForce">${icon("bolt")}Force Remove</button>`}</div>`;
  dr.classList.add("on");
  $("#dX").onclick = () => dr.classList.remove("on");
  if ($("#dOpen")) $("#dOpen").onclick = () => api("/api/open", { path: a.installLocation });
  if ($("#dUn")) $("#dUn").onclick = () => uninstall(a, "normal");
  if ($("#dForce")) $("#dForce").onclick = () => uninstall(a, "force");
}
async function uninstall(a, mode) {
  let ok;
  if (mode === "normal") ok = await confirmBox({ title: `Uninstall ${a.name}?`, html: `<p>The app's own uninstaller will open — complete the steps in its window.</p><p class="muted">If the uninstaller fails or is missing, use <b>Force Remove</b>.</p>`, okText: "Uninstall" });
  else ok = await confirmBox({ title: `FORCE REMOVE — ${a.name}`, danger: true, okText: "Force Remove", requireTick: "Yes, remove this app no matter what",
    html: `<p>These steps will run:</p><ol style="margin:0 0 8px 18px;padding:0;color:#c3cbdb;font-size:12.8px;line-height:1.7">
      <li>Run the silent uninstaller (if available)</li><li><b>Close</b> the app's running programs</li><li>Remove the app's Windows services</li>
      <li><b>Force delete</b> the install folder (taking ownership + permission)</li><li>Clean the registry entry + Start Menu / Desktop shortcuts</li></ol>
      ${a.installLocation ? `<div class="plist">${esc(a.installLocation)}</div>` : ""}
      <div class="banner red mt">${icon("warn")}<div>This cannot be undone. Locked files are removed after a restart.</div></div>` });
  if (!ok) return;
  $("#drawer").classList.remove("on");
  await runJob(api("/api/apps/uninstall", { id: a.id, mode }), j => { if (j.ok) { AF.data.apps = AF.data.apps.filter(x => x.id !== a.id); renderApps(); } });
}

// ------------------------------------------------------------------ leftovers
const LF = { data: null, filter: "all", q: "", polling: false };
const KIND = { program: ["Program (exe) — unregistered", "b-hid"], data: ["Data only — app gone", "b-info"], empty: ["Empty folder", "b-mut"], store: ["Store app data", "b-cyan"] };
const CONF = { high: ["High", "b-ok", "Unused for months — safe"], medium: ["Medium", "b-warn", "Changed a few weeks ago"], low: ["Low", "b-bad", "Used recently — be careful"] };
$("#leftQ").oninput = e => { LF.q = e.target.value.toLowerCase(); renderLeft(); };
async function loadLeft(force) {
  topActs(`<button class="btn pri" id="lScan"><svg data-i="scan"></svg>${LF.data?.loaded ? "Scan again" : "Scan"}</button>`);
  $("#lScan").onclick = () => loadLeft(true);
  try { LF.data = await api("/api/leftovers" + (force || !LF.data ? "?refresh=1" : "")); } catch (e) { toast(e.message, true); return; }
  renderLeft();
  if (!LF.polling) pollLeft();
}
async function pollLeft() {
  LF.polling = true;
  while (true) {
    await sleep(1200);
    try { LF.data = await api("/api/leftovers"); } catch { break; }
    if (curPage === "left") renderLeft();
    if (!LF.data.loading) break;
  }
  LF.polling = false;
}
function renderLeft() {
  const d = LF.data; if (!d) return;
  const items = d.items || [];
  $("#cntLeft").hidden = !items.length; $("#cntLeft").textContent = items.length;
  const sum = f => items.filter(f).reduce((s, x) => s + x.size, 0);
  $("#leftTiles").innerHTML = [
    ["Leftover folders", nfmt(items.length), fmt(d.total) + " total", "#4f8cff"],
    ["High confidence", fmt(sum(x => x.conf === "high")), items.filter(x => x.conf === "high").length + " folders — safe to delete", "#22c55e"],
    ["Program files (exe)", fmt(sum(x => x.kind === "program")), items.filter(x => x.kind === "program").length + " not shown in Settings", "#b48cff"],
    ["Data only / empty", fmt(sum(x => x.kind === "data" || x.kind === "empty" || x.kind === "store")), items.filter(x => x.kind !== "program").length + " folders", "#f5a524"],
  ].map(t => `<div class="tile"><div class="k"><i style="background:${t[3]}"></i>${t[0]}</div><div class="v">${t[1]}</div><div class="s">${t[2]}</div></div>`).join("");
  const F = [["all", "All"], ["high", "High confidence"], ["program", "Program (exe)"], ["data", "Data only"], ["empty", "Empty"], ["store", "Store data"]];
  const m = (x, f) => f === "all" || x.conf === f || x.kind === f;
  $("#leftChips").innerHTML = F.map(([k, l]) => `<button class="chip ${LF.filter === k ? "on" : ""}" data-f="${k}">${l}<span class="n">${items.filter(x => m(x, k)).length}</span></button>`).join("");
  $$("#leftChips [data-f]").forEach(el => el.onclick = () => { LF.filter = el.dataset.f; renderLeft(); });
  const st = $("#leftStage"); st.hidden = !d.loading; if (d.loading) st.innerHTML = `<div class="prog"><div class="spin"></div><div>${esc(d.stage || "Scanning…")}</div><div class="indet"></div></div>`;
  const list = items.filter(x => m(x, LF.filter) && (!LF.q || x.path.toLowerCase().includes(LF.q)));
  if (!list.length) { $("#leftTbl").innerHTML = `<div class="empty">${d.loading ? "Searching…" : d.loaded ? "No leftover folders found 👌" : "Press the Scan button"}</div>`; return; }
  const max = Math.max(1, ...list.map(x => x.size));
  $("#leftTbl").innerHTML = `<table class="tbl"><thead><tr><th><input type="checkbox" class="cb" id="lAll"></th><th>Folder</th><th>Kahan</th><th>Type</th><th class="num">Size</th><th class="num">Files</th><th class="num">Last change</th><th>Confidence</th><th></th></tr></thead><tbody>${list.map((x, i) => `<tr data-i="${i}">
    <td style="width:34px"><input type="checkbox" class="cb" ${x.locked ? "disabled" : ""}></td>
    <td><div class="nm"><div class="ico folder">${icon("folder")}</div><div class="t"><b>${esc(x.name)}</b><small class="mono">${esc(x.path)}</small></div></div></td>
    <td class="muted">${esc(x.where)}</td>
    <td><span class="badge ${KIND[x.kind]?.[1] || "b-mut"}" title="${esc(x.kindText)}">${esc(KIND[x.kind]?.[0] || x.kind)}</span></td>
    <td class="num"><div class="sizecell"><b>${fmt(x.size)}</b><div class="bar"><i style="width:${x.size / max * 100}%"></i></div></div></td>
    <td class="num muted">${nfmt(x.files)}</td><td class="num muted">${dfmt(x.newest)}</td>
    <td><span class="badge ${CONF[x.conf]?.[1]}" title="${esc(x.why)}">${CONF[x.conf]?.[0]}</span></td>
    <td><button class="btn sm ghost" data-ex>${icon("ext")}</button></td></tr>`).join("")}</tbody></table>`;
  $$("#leftTbl tr[data-i]").forEach(tr => {
    const x = list[+tr.dataset.i], cb = $("input", tr);
    cb.onchange = () => { tr.classList.toggle("sel", cb.checked); selToggle("left", x.path, x.size, cb.checked); };
    $("[data-ex]", tr).onclick = () => api("/api/open", { path: x.path });
  });
  $("#lAll").onchange = e => $$("#leftTbl tbody input.cb:not(:disabled)").forEach(cb => { cb.checked = e.target.checked; cb.onchange(); });
}

// ------------------------------------------------------------------ cleaner
const CL = { data: null, picked: null };
async function loadClean(force) {
  topActs(`<button class="btn" id="cScan"><svg data-i="refresh"></svg>Scan again</button><button class="btn pri" id="cGo"><svg data-i="broom"></svg>Clean selected</button>`);
  $("#cScan").onclick = () => loadClean(true);
  $("#cGo").onclick = doClean;
  try { CL.data = await api("/api/cleaner" + (force || !CL.data ? "?refresh=1" : "")); } catch (e) { toast(e.message, true); return; }
  renderClean();
  while (CL.data.loading) { await sleep(900); CL.data = await api("/api/cleaner"); if (curPage === "clean") renderClean(); }
}
function renderClean() {
  const d = CL.data; const items = d.items || [];
  if (!CL.pickedInit && items.length) { CL.picked = new Set(items.filter(i => i.default).map(i => i.id)); CL.pickedInit = true; }
  CL.picked = CL.picked || new Set();
  const picked = items.filter(i => CL.picked.has(i.id));
  const selSize = picked.reduce((s, i) => s + i.size, 0);
  $("#cleanTiles").innerHTML = [["Can be cleaned", fmt(d.total), items.length + " categories", "#4f8cff"], ["Selected", fmt(selSize), picked.length + " categories", "#22c55e"],
  ["Browser cache", fmt(items.filter(i => i.group === "Browsers").reduce((s, i) => s + i.size, 0)), "passwords/history safe", "#22c3d6"], ["Big wins", fmt(items.filter(i => i.group === "Big wins" || i.id === "recycle").reduce((s, i) => s + i.size, 0)), "Windows.old / Recycle Bin", "#f5a524"]]
    .map(t => `<div class="tile"><div class="k"><i style="background:${t[3]}"></i>${t[0]}</div><div class="v">${t[1]}</div><div class="s">${t[2]}</div></div>`).join("");
  $("#cleanStage").hidden = !d.loading;
  if (d.loading) $("#cleanStage").innerHTML = `<div class="prog"><div class="spin"></div>Looking for cache and temp files…<div class="indet"></div></div>`;
  const groups = [...new Set(items.map(i => i.group))];
  $("#cleanList").innerHTML = groups.map(g => `<div class="card mb"><h3>${esc(g)}<span class="r">${fmt(items.filter(i => i.group === g).reduce((s, i) => s + i.size, 0))}</span></h3>
    ${items.filter(i => i.group === g).map(i => `<div class="qw"><input type="checkbox" class="cb" data-id="${i.id}" ${CL.picked.has(i.id) ? "checked" : ""}>
      <div class="sp"><b>${esc(i.name)} ${i.risk === "care" ? '<span class="badge b-warn">careful</span>' : '<span class="badge b-ok">safe</span>'}</b><small>${esc(i.desc)}</small></div>
      <div class="sz">${d.loading && !i.size ? '<span class="dim">…</span>' : fmt(i.size)}</div></div>`).join("")}</div>`).join("") || (d.loading ? "" : `<div class="empty">Nothing found</div>`);
  $$("#cleanList [data-id]").forEach(cb => cb.onchange = () => { cb.checked ? CL.picked.add(cb.dataset.id) : CL.picked.delete(cb.dataset.id); renderClean(); });
}
async function doClean() {
  const items = (CL.data?.items || []).filter(i => CL.picked?.has(i.id));
  if (!items.length) return toast("Select something first", true);
  const care = items.filter(i => i.risk === "care");
  const ok = await confirmBox({ title: `Clean ${items.length} categories? (${fmt(items.reduce((s, i) => s + i.size, 0))})`,
    html: `<div class="plist">${items.map(i => esc(i.name) + " — " + fmt(i.size)).join("<br>")}</div>${care.length ? `<div class="banner warn mt">${icon("warn")}<div>${care.map(i => `<b>${esc(i.name)}</b>`).join(", ")}: ${esc(care.map(i => i.desc).join(" "))}</div></div>` : ""}
    <p class="muted">Tip: close your browsers before cleaning, otherwise their cache will be skipped.</p>`, okText: "Clean", danger: care.length > 0 });
  if (!ok) return;
  await runJob(api("/api/cleaner/clean", { ids: items.map(i => i.id) }), () => setTimeout(() => loadClean(true), 600));
}

// ------------------------------------------------------------------ speed
const SPEED = [
  ["freeram", "Free up RAM", "Release unused memory from all apps — useful when the PC feels stuck.", "ram", "#22c3d6"],
  ["flushdns", "DNS flush", "Helps when websites fail to load.", "globe", "#4f8cff"],
  ["power_high", "High Performance", "Power plan max — charging pe best speed.", "bolt", "#f5a524"],
  ["power_ultimate", "Ultimate Performance", "Fastest power plan (uses more battery).", "bolt", "#f04848"],
  ["power_balanced", "Balanced (normal)", "Back to the normal power plan.", "bolt", "#22c55e"],
  ["hiber_off", "Hibernation off", "Removes hiberfil.sys — frees several GB. (Sleep keeps working)", "moon", "#7c5cff"],
  ["optimize", "Drive optimize", "TRIM for SSDs / defrag for HDDs — keeps the drive fast.", "disk", "#4f8cff"],
  ["storagesense", "Windows component cleanup", "Cleans old Windows update components (WinSxS) — can free several GB.", "broom", "#22c55e"],
  ["sfc", "System files repair (SFC)", "Finds and repairs corrupted Windows files (10–20 min).", "wrench", "#f5a524"],
  ["dism", "Windows image repair (DISM)", "Use if SFC cannot fix it (internet required, 10–30 min).", "wrench", "#f5a524"],
  ["restartexplorer", "Explorer restart", "If the taskbar or desktop is stuck.", "refresh", "#8a94a9"],
  ["hiber_on", "Hibernation on", "Turn hibernation back on.", "moon", "#8a94a9"],
];
async function loadSpeed() {
  topActs("");
  $("#speedCards").innerHTML = SPEED.map(s => `<div class="card speed"><div class="t"><div class="ic" style="background:${s[4]}22;color:${s[4]}">${icon(s[3])}</div><b>${s[1]}</b></div><p>${s[2]}</p><div><button class="btn sm" data-a="${s[0]}">Run</button></div></div>`).join("");
  $$("#speedCards [data-a]").forEach(b => b.onclick = async () => {
    const s = SPEED.find(x => x[0] === b.dataset.a);
    if (!await confirmBox({ title: "Run " + s[1] + "?", html: `<p>${esc(s[2])}</p>`, okText: "Run" })) return;
    await runJob(api("/api/speed/run", { action: s[0] }), () => speedStat());
  });
  speedStat(); loadStartup();
}
async function speedStat() {
  const s = await api("/api/speed/status").catch(() => null); if (!s) return;
  $("#speedTiles").innerHTML = [["Power plan", esc(s.plan || "—"), "currently active", "#f5a524"], ["RAM", s.ramLoad + "% use", fmt(s.ramFree) + " free of " + fmt(s.ramTotal), "#22c3d6"],
  ["Hibernation file", s.hiberfil ? fmt(s.hiberfil) : "Off", s.hiberfil ? "turn off to free space" : "already off", "#7c5cff"], ["Startup apps on", s.startupOn, "fewer = faster boot", "#4f8cff"]]
    .map(t => `<div class="tile"><div class="k"><i style="background:${t[3]}"></i>${t[0]}</div><div class="v" style="font-size:19px">${t[1]}</div><div class="s">${t[2]}</div></div>`).join("");
}
async function loadStartup() {
  $("#startTbl").innerHTML = `<div class="prog" style="border:0"><div class="spin"></div>Reading startup apps…</div>`;
  const items = await api("/api/startup").catch(e => (toast(e.message, true), []));
  if (!items.length) { $("#startTbl").innerHTML = `<div class="empty">No startup apps</div>`; return; }
  $("#startTbl").innerHTML = `<table class="tbl"><thead><tr><th style="width:60px">On/Off</th><th>App</th><th>Source</th><th>Official?</th></tr></thead><tbody>${items.map((s, i) => `<tr data-i="${i}">
    <td><label class="tg"><input type="checkbox" ${s.enabled ? "checked" : ""}><span></span></label></td>
    <td><div class="nm"><div class="t"><b>${esc(s.name)}</b><small class="mono">${esc(s.command)}</small></div></div></td>
    <td class="muted">${esc(s.where)}</td><td>${officialBadge(s.official, s.signer)}</td></tr>`).join("")}</tbody></table>`;
  $$("#startTbl tr[data-i]").forEach(tr => {
    const s = items[+tr.dataset.i], cb = $("input", tr);
    cb.onchange = async () => {
      try { await api("/api/startup/set", { id: s.id, enable: cb.checked }); toast(`${s.name}: startup ${cb.checked ? "ON" : "OFF"}`); speedStat(); }
      catch (e) { cb.checked = !cb.checked; toast(e.message, true); }
    };
  });
}

// ------------------------------------------------------------------ drivers
const DV = { data: null, q: "", f: "all" };
$("#drvQ").oninput = e => { DV.q = e.target.value.toLowerCase(); renderDrv(); };
async function loadDrivers(force) {
  topActs(`<button class="btn" id="dvRef"><svg data-i="refresh"></svg>Refresh</button>`);
  $("#dvRef").onclick = () => loadDrivers(true);
  DV.data = await api("/api/drivers" + (force || !DV.data ? "?refresh=1" : "")).catch(e => (toast(e.message, true), null));
  renderDrv();
  while (DV.data?.loading) { await sleep(1000); DV.data = await api("/api/drivers"); if (curPage === "drivers") renderDrv(); }
}
function renderDrv() {
  const d = DV.data; if (!d) return;
  const it = d.items || [];
  const c = s => it.filter(x => x.status === s).length;
  $("#drvTiles").innerHTML = [["Total drivers", it.length, "all devices", "#4f8cff"], ["Official (WHQL)", c("whql"), "Microsoft certified", "#22c55e"], ["Signed (3rd party)", c("signed"), "vendor signed, not WHQL", "#f5a524"], ["Unsigned", c("unsigned"), "no signature", "#f04848"]]
    .map(t => `<div class="tile"><div class="k"><i style="background:${t[3]}"></i>${t[0]}</div><div class="v">${t[1]}</div><div class="s">${t[2]}</div></div>`).join("");
  $("#drvChips").innerHTML = [["all", "All"], ["whql", "Official"], ["signed", "3rd party"], ["unsigned", "Unsigned"]].map(([k, l]) => `<button class="chip ${DV.f === k ? "on" : ""}" data-f="${k}">${l}</button>`).join("");
  $$("#drvChips [data-f]").forEach(b => b.onclick = () => { DV.f = b.dataset.f; renderDrv(); });
  if (d.loading && !it.length) { $("#drvTbl").innerHTML = `<div class="prog" style="border:0"><div class="spin"></div>Reading drivers…</div>`; return; }
  if (d.err && !it.length) { $("#drvTbl").innerHTML = `<div class="empty">Could not read drivers: ${esc(d.err)}</div>`; return; }
  const list = it.filter(x => (DV.f === "all" || x.status === DV.f) && (!DV.q || (x.name + x.provider + x.class).toLowerCase().includes(DV.q)));
  const B = { whql: `<span class="badge b-ok">${icon("check")}Official (WHQL)</span>`, signed: `<span class="badge b-warn">Signed — 3rd party</span>`, unsigned: `<span class="badge b-bad">${icon("x")}Unsigned</span>` };
  $("#drvTbl").innerHTML = `<table class="tbl"><thead><tr><th>Device</th><th>Type</th><th>Provider</th><th>Version</th><th class="num">Date</th><th>Status</th><th></th></tr></thead><tbody>${list.map(x => `<tr>
    <td><div class="nm"><div class="ico" style="background:#162036;color:#8db4ff">${icon("chip")}</div><div class="t"><b>${esc(x.name)}</b><small class="mono">${esc(x.inf)}${x.signer ? " · " + esc(x.signer) : ""}</small></div></div></td>
    <td class="muted">${esc(x.class || "—")}</td><td>${esc(x.provider)}</td><td class="mono">${esc(x.version)}</td><td class="num muted">${esc(x.date || "—")}</td><td>${B[x.status]}</td><td>${icon("lock", 'class="lockic" style="color:var(--dim)"')}</td></tr>`).join("")}</tbody></table>`;
}

// ------------------------------------------------------------------ settings
async function loadSettings() {
  const info = INFO || await loadInfo();
  $("#expert").checked = !!info.settings?.expertMode;
  $("#aboutKv").innerHTML = `<span>App</span><span>${esc(info.app)} v${esc(info.version)}</span><span>Admin</span><span>${info.admin ? "Yes" : "No"}</span><span>Windows</span><span>${esc(info.sys.os)}</span><span>Data</span><span class="mono">%LOCALAPPDATA%\\StorageSenseX</span>`;
}
$("#expert").onchange = async e => {
  if (e.target.checked && !await confirmBox({ title: "Turn on Expert Mode?", danger: true, okText: "Turn on", html: `<p>Runtimes, PC-vendor tools and Windows system apps can then be deleted too. The Windows folder and drivers always stay protected.</p>`, requireTick: "I understand" })) { e.target.checked = false; return; }
  const s = await api("/api/settings", { expertMode: e.target.checked });
  if (INFO) INFO.settings = s; AF.data = null;
  toast("Expert Mode " + (s.expertMode ? "ON" : "OFF"));
};
$("#btnQuit").onclick = async () => { if (await confirmBox({ title: "Close the app?", html: "", okText: "Close" })) { await api("/api/quit", {}).catch(() => { }); document.body.innerHTML = '<div class="empty" style="padding-top:30vh">StorageSense X has been closed. You can close this window.</div>'; } };

document.addEventListener("keydown", e => { if (e.key === "Escape") { $("#drawer").classList.remove("on"); if (!$("#ov").dataset.lock) closeModal(); } });
hydrateIcons();
go("dash");
loadInfo().then(i => { if (window.I18N && i.settings?.language) I18N.setLang(i.settings.language, false); }).catch(() => { });
