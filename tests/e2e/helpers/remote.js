import { spawn } from "node:child_process";

// Controls a Chromium inside the browser's container, through the pipes of "docker exec". It has the policies, the
// proxy and the display of the browser that the user sees, but its own profile unless another one is given.
export class RemoteBrowser {
  #process;
  #next = 1;
  #pending = new Map();
  #waiting = [];
  #session;

  static async start(container, { profile = `/tmp/test-profile-${Date.now()}`, args = [], language = undefined } = {}) {
    const remote = new RemoteBrowser();
    remote.#process = spawn("docker", [
      ...["exec", "--interactive", "--env", "WAYLAND_DISPLAY=wayland-0"],
      ...(language ? ["--env", `LANGUAGE=${language}`] : []),
      ...[container, "bash", "-c"],
      // Descriptors 3 and 4 are those of --remote-debugging-pipe.
      'exec 3<&0 4>&1 >/dev/null 2>&1; exec /usr/lib/chromium/chromium --remote-debugging-pipe "$@"',
      ...["bash", `--user-data-dir=${profile}`, "--ozone-platform=wayland", "--password-store=basic", "--no-first-run"],
      ...["--start-maximized", ...args, "about:blank"],
    ]);
    remote.#listen();
    await remote.send("Target.setDiscoverTargets", { discover: true });
    const { targetInfos } = await remote.send("Target.getTargets");
    let page = targetInfos.find(({ type }) => type === "page");
    page ??= (await remote.event("Target.targetCreated", ({ targetInfo }) => targetInfo.type === "page")).targetInfo;
    ({ sessionId: remote.#session } = await remote.send("Target.attachToTarget", {
      targetId: page.targetId,
      flatten: true,
    }));
    await remote.page("Page.enable");
    return remote;
  }

  #listen() {
    let buffer = "";
    this.#process.stdout.setEncoding("utf8").on("data", (data) => {
      const messages = (buffer + data).split("\0");
      buffer = messages.pop();
      for (const message of messages) this.#receive(JSON.parse(message));
    });
  }

  #receive({ id, result, error, method, params }) {
    if (id) {
      const { resolve, reject } = this.#pending.get(id);
      this.#pending.delete(id);
      if (error) reject(new Error(error.message));
      else resolve(result);
    } else {
      for (const waiting of this.#waiting.filter((one) => one.method === method && one.accepts(params))) {
        this.#waiting.splice(this.#waiting.indexOf(waiting), 1);
        waiting.resolve(params);
      }
    }
  }

  // Sends a command of the Chrome DevTools Protocol to the browser.
  send(method, params = {}, sessionId = undefined) {
    const id = this.#next++;
    return new Promise((resolve, reject) => {
      this.#pending.set(id, { resolve, reject });
      this.#process.stdin.write(`${JSON.stringify({ id, method, params, sessionId })}\0`);
    });
  }

  // The same, to the page.
  page(method, params) {
    return this.send(method, params, this.#session);
  }

  event(method, accepts = () => true) {
    return new Promise((resolve) => {
      this.#waiting.push({ method, accepts, resolve });
    });
  }

  // Returns the error of the navigation, or undefined.
  async goto(url) {
    const loaded = this.event("Page.loadEventFired");
    const { errorText, isDownload } = await this.page("Page.navigate", { url });
    if (!isDownload) await loaded;
    return errorText;
  }

  async evaluate(expression) {
    const { result, exceptionDetails } = await this.page("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
      userGesture: true,
    });
    if (exceptionDetails) throw new Error(exceptionDetails.exception?.description ?? exceptionDetails.text);
    return result.value;
  }

  async close() {
    const closed = new Promise((resolve) => {
      this.#process.on("close", resolve);
    });
    await this.send("Browser.close");
    await closed;
  }
}
