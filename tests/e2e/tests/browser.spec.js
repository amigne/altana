import { setTimeout } from "node:timers/promises";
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

test("the data of websites and the cache are limited", async () => {
  // These are the options of the browser that the user sees. Its limit is 500 MiB in these tests.
  const command = `pgrep --oldest --list-full --full -- '^/usr/lib/chromium/chromium --user-data-dir=${profile}' || true`;
  let options;
  await expect(async () => {
    const all = (await inside("chromium", command)).split(" ");
    options = all.filter((option) => /^--(disk-cache-size|enable-features)=/.test(option));
    expect(options).toHaveLength(2);
  }).toPass({ timeout: 20_000 });
  const own = "/tmp/limited-profile";
  await start({ profile: own, args: ["--ignore-certificate-errors", ...options] });
  await remote.goto("https://site.test/");
  const [written, error] = await remote.evaluate(`(async () => {
    const directory = await navigator.storage.getDirectory();
    const block = new Uint8Array(20_000_000);
    for (let i = 0; i < 40; i++) {
      try {
        const file = await directory.getFileHandle("file" + i, { create: true });
        const writer = await file.createWritable();
        await writer.write(block);
        await writer.close();
      } catch (error) {
        return [i * block.length, error.name];
      }
    }
    return [40 * block.length, "none"];
  })()`);
  // Depending on the moment, the write or the end of the file fails.
  expect(["QuotaExceededError", "AbortError"]).toContain(error);
  expect(written).toBeGreaterThan(100_000_000);
  expect(written).toBeLessThan(420_000_000);

  // Nothing from a site whose certificate is not valid is kept in the cache.
  await remote.goto(site);
  await remote.evaluate(`(async () => {
    for (let i = 0; i < 50; i++) await (await fetch("/download/cached?size=4000000&i=" + i)).arrayBuffer();
  })()`);
  const cache = Number((await inside("chromium", `du --summarize --bytes ${own}/Default/Cache`)).split("\t")[0]);
  expect(cache).toBeGreaterThan(4_000_000);
  expect(cache).toBeLessThan(80_000_000);
  await remote.close();
  remote = undefined;
  await inside("chromium", `rm -r ${own}`);
});

test("Chromium starts again without the data of websites when the profile is too large", async () => {
  // Chromium has no limit for the local storage of all sites together.
  const own = "/tmp/storage-profile";
  await start({ profile: own });
  await remote.goto(site);
  await remote.evaluate("localStorage.setItem('test', 'yes')");
  await remote.close();
  remote = undefined;
  const data = "Default/Local Storage/leveldb";
  await expect.poll(() => inside("chromium", `grep --recursive --text --count test '${own}/${data}' || true`)).toMatch(/:[1-9]/);
  await inside("chromium", `rm -r ${own}`);

  const browser = () => inside("chromium", `pgrep --oldest --full -- '^/usr/lib/chromium/chromium --user-data-dir=${profile}' || true`);
  await expect.poll(browser, { timeout: 20_000 }).not.toBe("");
  const before = await browser();
  const large = `${profile}/${data}/large`;
  const temporary = `${profile}/Default/blob_storage/large`;
  const kept = `${profile}/Default/kept`;
  const fill = (file) => inside("chromium", `mkdir -p "$(dirname '${file}')"; head -c 600000000 /dev/zero >'${file}'`);
  const left = () => inside("chromium", `ls '${large}' '${temporary}' '${kept}' 2>/dev/null || true`);
  const startsAgain = async (process) => {
    await expect.poll(async () => ["", process].includes(await browser()), { timeout: 30_000 }).toBe(false);
    return browser();
  };
  // Temporary data is deleted first, and that of websites only if this is not enough.
  await inside("chromium", `touch '${large}' '${kept}'`);
  await fill(temporary);
  const second = await startsAgain(before);
  expect((await left()).split("\n").sort()).toEqual([large, kept].sort());
  await fill(large);
  const third = await startsAgain(second);
  expect(await left()).toBe(kept);
  // Chromium does not start again and again when something else is too large.
  await fill(kept);
  const last = await startsAgain(third);
  await setTimeout(12_000);
  expect(await browser()).toBe(last);
  await inside("chromium", `rm '${kept}'`);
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
