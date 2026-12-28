import { texts } from "./texts.js";

const refreshInterval = 2000;
const find = (selector, parent = document) => parent.querySelector(selector);
const rows = new Map();
let language = localStorage.getItem("language") ?? (navigator.language.startsWith("fr") ? "fr" : "en");
let list;
// How far the clock of the server is ahead of the one of this computer.
let clockDifference = 0;
let problem;

const text = (key, ...values) => {
  const found = texts[language][key];
  return typeof found === "function" ? found(...values) : found;
};

function formatSize(bytes) {
  let unit = 0;
  // As Chromium and Windows count.
  while (bytes >= 1024 && unit < text("units").length - 1) {
    bytes /= 1024;
    unit++;
  }
  const number = new Intl.NumberFormat(language, { maximumFractionDigits: unit > 0 && bytes < 100 ? 1 : 0 });
  return `${number.format(bytes)} ${text("units")[unit]}`;
}

const formatDate = (date) =>
  new Intl.DateTimeFormat(language === "en" ? "en-GB" : language, { dateStyle: "medium", timeStyle: "short" }).format(
    new Date(date),
  );

// Two units at most: "4 h 59 min", "9 min 5 s", "10 min".
function formatDuration(seconds) {
  const units = [
    [86_400, "day"],
    [3600, "hour"],
    [60, "minute"],
    [1, "second"],
  ];
  const first = Math.max(
    0,
    units.findIndex(([size]) => seconds >= size),
  );
  const parts = [];
  let rest = seconds;
  for (const [size, unit] of seconds < 1 ? [units[3]] : units.slice(first, first + 2)) {
    const count = Math.floor(rest / size);
    rest -= count * size;
    if (count > 0 || seconds < 1) {
      parts.push(new Intl.NumberFormat(language, { style: "unit", unit, unitDisplay: "short" }).format(count));
    }
  }
  return parts.join(" ");
}

function translate(parent) {
  for (const element of parent.querySelectorAll("[data-text]")) element.textContent = text(element.dataset.text);
}

function set(element, value) {
  // A change of the text, even to the same one, would lose the selection of the user.
  if (element.textContent !== value) element.textContent = value;
}

function createRow(file) {
  const row = find("#file").content.firstElementChild.cloneNode(true);
  translate(row);
  row.dataset.id = file.id;
  set(find("bdi", row), file.name);
  const transfer = find(".transfer", row);
  transfer.href = `/api/files/${file.id}/content`;
  transfer.setAttribute("aria-label", text("downloadFile", file.name));
  const deletion = find(".delete", row);
  deletion.setAttribute("aria-label", text("deleteFile", file.name));
  deletion.addEventListener("click", () => confirmDeletion(file));
  return row;
}

function updateRow(row, file) {
  const state = file.transferring ? "transferring" : file.state;
  row.dataset.state = state;
  set(find(".state", row), text("states")[state]);
  set(find(".size", row), formatSize(file.size));
  find(".transfer", row).hidden = file.area !== "download" || file.state === "incomplete";
  for (const element of row.querySelectorAll(".dated")) element.hidden = !file.expiresAt;
  if (!file.expiresAt) return;
  set(find(".date", row), formatDate(file.completedAt));
  const seconds = Math.ceil((Date.parse(file.expiresAt) - Date.now() - clockDifference) / 1000);
  // The server does not delete a file that it is sending.
  set(find(".expiry", row), file.transferring ? text("afterTransfer") : formatDate(file.expiresAt));
  let left = "–";
  if (!file.transferring) left = seconds > 0 ? formatDuration(seconds) : text("soon");
  set(find(".left", row), left);
}

// Tells which files were refused because of a limit, until the user closes the message.
function renderNotices() {
  const shown = find("#notices");
  if (shown.dataset.ids === String(list.notices.map(({ id }) => id))) return;
  shown.dataset.ids = list.notices.map(({ id }) => id);
  shown.replaceChildren(
    ...list.notices.map(({ id, name, reason, limit }) => {
      const item = document.createElement("li");
      const message = document.createElement("span");
      // Chromium gives a name to a file only at the end of its download.
      const temporary = name.startsWith(".") || name.endsWith(".crdownload");
      message.textContent = text("notices")[reason](temporary ? text("unnamed") : text("quoted", name), formatSize(limit));
      const button = document.createElement("button");
      button.type = "button";
      button.textContent = text("dismiss");
      button.addEventListener("click", async () => {
        await request(`/api/notices/${id}`, { method: "DELETE" }).catch(() => undefined);
        await refresh();
      });
      item.append(message, button);
      return item;
    }),
  );
}

function render() {
  const message = find("#problem");
  message.hidden = !problem;
  set(message, problem ? text(...problem) : "");
  if (!list) return;
  set(find("#rules"), list.deleteAfterTransfer ? text("rules", formatDuration(list.graceSeconds)) : text("rulesKept"));
  renderNotices();
  const present = new Set(list.files.map(({ id }) => id));
  for (const [id, row] of rows) {
    if (present.has(id)) continue;
    row.remove();
    rows.delete(id);
  }
  // The most recent file comes first.
  for (const file of list.files) {
    if (!rows.has(file.id)) {
      rows.set(file.id, createRow(file));
      find(`#${file.area}`).prepend(rows.get(file.id));
    }
    updateRow(rows.get(file.id), file);
  }
  for (const area of ["download", "upload"]) {
    find(`#${area}`).parentElement.querySelector(".empty").hidden = list.files.some((file) => file.area === area);
  }
}

// An answer of the login service means that the session has ended: the page then leads to the login.
async function request(url, options) {
  const response = await fetch(url, { cache: "no-store", ...options });
  if (response.redirected || response.status === 401) location.reload();
  return response;
}

async function refresh() {
  try {
    const response = await request("/api/files");
    if (!response.ok) throw new Error(response.statusText);
    list = await response.json();
    clockDifference = Date.parse(list.now) - Date.now();
    if (problem?.[0] === "unreachable") problem = undefined;
  } catch {
    problem = ["unreachable"];
  }
  render();
}

async function confirmDeletion({ id, name }) {
  const dialog = find("#confirmation");
  set(find("#question"), text("question", name));
  dialog.returnValue = "";
  dialog.showModal();
  await new Promise((resolve) => {
    dialog.addEventListener("close", resolve, { once: true });
  });
  if (dialog.returnValue !== "delete") return;
  const response = await request(`/api/files/${id}`, { method: "DELETE" }).catch(() => undefined);
  // The file may have expired in the meantime.
  problem = response?.ok || response?.status === 404 ? undefined : ["notDeleted", name];
  await refresh();
}

function setLanguage(chosen) {
  language = chosen;
  document.documentElement.lang = chosen;
  find("#language").value = chosen;
  translate(document);
  for (const row of rows.values()) row.remove();
  rows.clear();
  delete find("#notices").dataset.ids;
  render();
}

find("#language").addEventListener("change", ({ target }) => {
  localStorage.setItem("language", target.value);
  setLanguage(target.value);
});
setLanguage(language in texts ? language : "en");

async function follow() {
  // A hidden page does not keep the session alive.
  if (document.visibilityState === "visible") await refresh();
  setTimeout(follow, refreshInterval);
}
document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "visible") refresh();
});
setInterval(render, 1000);
follow();
