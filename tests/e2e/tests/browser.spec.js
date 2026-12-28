import { readFile } from "node:fs/promises";
import { expect, test } from "@playwright/test";
import { RemoteBrowser } from "../helpers/remote.js";
import { compose, container, docker, inside, site } from "../helpers/stack.js";

const policies = new URL("../../../src/chromium/files/etc/chromium/policies/", import.meta.url);
const profile = "/config/profile";

let remote;
const start = async (options) => {
  remote = await RemoteBrowser.start(container("chromium"), options);
};
test.afterEach(async () => {
  await remote?.close();
  remote = undefined;
});

test("Chromium accepts every policy", async () => {
  await start({ language: "en" });
  await remote.goto("chrome://policy");
  const read = () =>
    remote.evaluate(`(() => {
      const app = document.querySelector("policy-app");
      const rows = [...app.shadowRoot.querySelectorAll("policy-table")].flatMap((table) => [
        ...table.shadowRoot.querySelectorAll("policy-row"),
      ]);
      const text = (row) => row.shadowRoot.textContent.replace(/\\s+/g, " ").trim();
      return rows.map(text).filter((row) => row.includes(" Platform Machine "));
    })()`);
  const expected = [];
  for (const level of ["managed", "recommended"]) {
    expected.push(...Object.keys(JSON.parse(await readFile(new URL(`${level}/altana.json`, policies), "utf8"))));
  }
  await expect.poll(async () => (await read()).map((row) => row.split(" ")[0])).toEqual(expected.sort());
  for (const row of await read()) expect(row).toMatch(/ OK /);
});

test("the browser is in French and in Swiss time by default", async () => {
  await start();
  expect(await remote.evaluate("navigator.language")).toBe("fr-FR");
  expect(await remote.evaluate("Intl.DateTimeFormat().resolvedOptions().timeZone")).toBe("Europe/Zurich");
  await remote.goto("chrome://settings");
  expect(await remote.evaluate("document.title")).toBe("Paramètres");
});

test("local files cannot be browsed", async () => {
  await start();
  for (const url of ["file:///", "file:///etc/passwd", "view-source:file:///etc/passwd", "file://localhost/etc/passwd"]) {
    expect(await remote.goto(url), url).toBe("net::ERR_BLOCKED_BY_ADMINISTRATOR");
  }
});

test("websites are reached through the proxy, and nothing else is", async () => {
  await start();
  expect(await remote.goto(site)).toBeUndefined();
  expect(await remote.evaluate("document.title")).toBe("Test site");
  // Without the proxy, a local address would be reached directly.
  await remote.goto("http://127.0.0.1:3000/api/health");
  expect(await remote.evaluate("document.body.textContent")).toContain("egress (squid");
  const candidates = await remote.evaluate(`new Promise((resolve) => {
    const connection = new RTCPeerConnection({ iceServers: [{ urls: "stun:site.test:3478" }] });
    const found = [];
    connection.onicecandidate = ({ candidate }) => (candidate ? found.push(candidate.candidate) : resolve(found));
    connection.createDataChannel("test");
    connection.createOffer().then((offer) => connection.setLocalDescription(offer));
  })`);
  expect(candidates.filter((candidate) => / udp /i.test(candidate))).toEqual([]);
});

test("HTTPS and WebSockets work through the proxy", async () => {
  await start({ args: ["--ignore-certificate-errors"] });
  for (const [web, socket] of [
    ["http", "ws"],
    ["https", "wss"],
  ]) {
    expect(await remote.goto(`${web}://site.test/`)).toBeUndefined();
    expect(await remote.evaluate("document.title")).toBe("Test site");
    const answer = await remote.evaluate(`new Promise((resolve, reject) => {
      const socket = new WebSocket("${socket}://site.test/echo");
      socket.onopen = () => socket.send("hello");
      socket.onmessage = ({ data }) => resolve(data);
      socket.onerror = () => reject(new Error("${socket} failed"));
    })`);
    expect(answer).toBe("hello");
  }
});

test("downloads go to their own directory", async () => {
  await start();
  await remote.goto(site);
  await remote.goto(`${site}/download/report.bin?size=100000`);
  const files = "find /downloads -type f -ignore_readdir_race -printf '%p %s\\n'";
  await expect.poll(() => inside("chromium", files)).toBe("/downloads/report.bin 100000");
  await inside("chromium", "rm /downloads/report.bin");
});

test("the desktop offers no terminal, no sudo and no way to gain privileges", async () => {
  const commands = "sudo su doas pkexec xterm uxterm foot xfce4-terminal x-terminal-emulator apt pip python3 perl ssh";
  expect(await inside("chromium", `type -P ${commands} || true`)).toBe("");
  expect(await inside("chromium", "find / -xdev -perm /6000 -type f 2>/dev/null || true")).toBe("");
  expect(await inside("chromium", "ls /usr/share/applications")).toBe("chromium.desktop");
});

test("Chromium runs with its sandbox", async () => {
  const processes = await inside(
    "chromium",
    `for pid in $(pgrep --full -- --type=renderer); do
      [ "$pid" = $$ ] || awk '/^(NSpid|Seccomp_filters|CapEff):/ { $1 = ""; printf "%s;", $0 }' /proc/$pid/status; echo
    done; cat /proc/[0-9]*/cmdline | tr '\\0' '\\n' | grep -x -e '[-]-no-sandbox' || true`,
  );
  const renderers = processes.split("\n").filter(Boolean);
  expect(renderers.length).toBeGreaterThan(0);
  for (const renderer of renderers) expect(renderer).toMatch(/^( \d+){2,}; 0+; [2-9];$/);
});

test("the profile survives a restart and an update of the image", async () => {
  const stopUserBrowser = () => inside("chromium", "pkill --full '[a]ltana-browser chromium'; pkill chromium; sleep 1");
  await stopUserBrowser();
  await start({ profile });
  await remote.goto(`${site}/set-cookies`);
  await remote.evaluate("localStorage.setItem('kept', 'yes')");
  await remote.close();
  remote = undefined;

  const image = `${process.env.E2E_INSTANCE}-chromium`;
  const before = await docker("inspect", container("chromium"), "--format", "{{.Image}}");
  await docker("commit", "--change", "LABEL update=1", container("chromium"), image);
  await compose("up", "--detach", "--wait", "--no-build", "chromium");
  expect(await docker("inspect", container("chromium"), "--format", "{{.Image}}")).not.toBe(before);
  // Chromium itself has started again with this profile.
  await expect
    .poll(() => inside("chromium", `pgrep --count --full -- '^/usr/lib/chromium/chromium --user-data-dir=${profile}' || true`))
    .not.toBe("0");
  await compose("restart", "chromium");
  await compose("up", "--detach", "--wait", "--no-build", "chromium");

  await stopUserBrowser();
  await start({ profile });
  await remote.goto(`${site}/cookies`);
  expect(await remote.evaluate("document.body.textContent")).toBe("lasting=1; session=1");
  expect(await remote.evaluate("localStorage.getItem('kept')")).toBe("yes");
});
