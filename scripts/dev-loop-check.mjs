// Cross-platform acceptance harness for `lps dev`.
//
// It starts the real development runner against a generated application and
// proves:
//   - a busy requested port makes LPS choose another one without touching the
//     process that owns it;
//   - /up and /login answer through the real backend;
//   - SIGINT (Unix) or a graceful taskkill (Windows) stops LPS and every child
//     it owns, releases the port and exits successfully;
//   - with --browser-shim on Unix, the real launcher runs exactly once, with
//     the readiness URL, and --no-browser never calls it.
//
// The browser shim is an instrumented launcher, not a graphical session. A real
// graphical open is recorded separately in G16.
import { spawn, execFileSync } from "node:child_process";
import { setTimeout as sleep } from "node:timers/promises";
import { createServer } from "node:net";
import { chmodSync, existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import process from "node:process";

function arg(name, fallback = "") {
  const index = process.argv.indexOf(name);
  return index >= 0 && process.argv[index + 1] ? process.argv[index + 1] : fallback;
}

const binary = arg("--binary");
const target = arg("--target");
const timeout = Number(arg("--timeout-seconds", "300"));
const browserShim = process.argv.includes("--browser-shim");
if (!binary || !target) {
  console.error("usage: node scripts/dev-loop-check.mjs --binary ./lps --target app [--timeout-seconds 300] [--browser-shim]");
  process.exit(2);
}

let current = null;
let currentOutput = "";

function freePort() {
  return new Promise((resolve, reject) => {
    const server = createServer();
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      server.close((error) => (error ? reject(error) : resolve(port)));
    });
  });
}

function listen(server, port) {
  return new Promise((resolve, reject) => {
    server.on("error", reject);
    server.listen(port, "127.0.0.1", resolve);
  });
}

function start(port, { noBrowser, env }) {
  const args = ["dev", "--target", target, "--port", String(port), "--timeout", `${timeout}s`];
  if (noBrowser) args.push("--no-browser");
  const child = spawn(binary, args, {
    stdio: ["ignore", "pipe", "pipe"],
    windowsHide: true,
    env,
  });
  current = child;
  currentOutput = "";
  let readyURL = "";
  let busy = null;
  const exited = new Promise((resolve) => {
    child.on("exit", (code, signal) => resolve({ code, signal }));
  });
  const onChunk = (chunk) => {
    const text = chunk.toString();
    currentOutput += text;
    process.stdout.write(text);
    const match = text.match(/Application ready at (http:\/\/\S+)/);
    if (match && !readyURL) readyURL = match[1];
    const conflict = text.match(/port (\d+) is busy; using (\d+)/);
    if (conflict && !busy) busy = { requested: Number(conflict[1]), selected: Number(conflict[2]) };
  };
  child.stdout.on("data", onChunk);
  child.stderr.on("data", onChunk);
  return { child, exited, ready: () => readyURL, busy: () => busy };
}

async function waitForReady(run, deadline) {
  while (Date.now() < deadline) {
    if (run.ready()) return run.ready();
    if (run.child.exitCode !== null) throw new Error(`lps dev exited before readiness (${run.child.exitCode})`);
    await sleep(500);
  }
  throw new Error(`no readiness line within ${timeout}s`);
}

async function request(url, readBody = false) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 5000);
  try {
    const response = await fetch(url, { signal: controller.signal, redirect: "manual" });
    const body = readBody ? await response.text() : "";
    return { status: response.status, body };
  } finally {
    clearTimeout(timer);
  }
}

function forceKill(child) {
  if (process.platform === "win32") {
    try { execFileSync("taskkill", ["/PID", String(child.pid), "/T", "/F"], { stdio: "ignore" }); } catch {}
    return;
  }
  try {
    process.kill(-child.pid, "SIGKILL");
  } catch {
    child.kill("SIGKILL");
  }
}

async function stop(run) {
  if (run.child.exitCode !== null) return { code: run.child.exitCode, signal: null };
  let graceful = true;
  if (process.platform === "win32") {
    // Windows has no portable SIGINT for a native process tree. The documented
    // automation control file asks LPS itself to stop its process group.
    try {
      writeFileSync(join(target, ".lps", "dev.stop"), "");
    } catch {
      graceful = false;
    }
  } else {
    run.child.kill("SIGINT");
  }
  let result = await Promise.race([run.exited, sleep(20000).then(() => null)]);
  if (!result) {
    graceful = false;
    forceKill(run.child);
    result = await Promise.race([run.exited, sleep(5000).then(() => null)]);
  }
  if (process.platform === "win32") {
    try { rmSync(join(target, ".lps", "dev.stop"), { force: true }); } catch {}
  }
  if (!result) throw new Error("lps dev did not exit after the stop request");
  if (!graceful) throw new Error("lps dev did not stop gracefully; a forced kill was needed");
  return result;
}

async function assertPortReleased(url) {
  await sleep(1000);
  try {
    await request(`${url}/up`);
    throw new Error(`the development server is still listening at ${url}`);
  } catch (error) {
    if (String(error).includes("still listening")) throw error;
  }
}

async function runCycle({ noBrowser, port, env, expectBusy }) {
  const run = start(port, { noBrowser, env });
  const url = await waitForReady(run, Date.now() + timeout * 1000);
  const up = await request(`${url}/up`);
  const login = await request(`${url}/login`, true);
  if (up.status < 200 || up.status >= 400) throw new Error(`/up returned ${up.status}`);
  if (login.status < 200 || login.status >= 400) throw new Error(`/login returned ${login.status}`);
  if (!login.body.trim()) throw new Error("/login returned an empty body");
  if (expectBusy) {
    const busy = run.busy();
    if (!busy) throw new Error(`a busy port ${expectBusy} did not produce the documented fallback message`);
    if (busy.requested !== expectBusy) throw new Error(`fallback reported port ${busy.requested}; expected ${expectBusy}`);
    if (new URL(url).port === String(expectBusy)) throw new Error(`lps dev kept the busy port ${expectBusy}`);
  }
  const result = await stop(run);
  if (result.code !== 0) {
    throw new Error(`lps dev exited with ${result.code} after the stop request`);
  }
  await assertPortReleased(url);
  current = null;
  return { url, output: currentOutput };
}

function createBrowserShim() {
  const dir = mkdtempSync(join(tmpdir(), "lps-browser-"));
  const record = join(dir, "opened.txt");
  if (process.platform === "darwin") {
    writeFileSync(join(dir, "open"), `#!/bin/sh\nprintf '%s\\n' "$1" >> '${record}'\n`);
    chmodSync(join(dir, "open"), 0o755);
  } else if (process.platform !== "win32") {
    writeFileSync(join(dir, "xdg-open"), `#!/bin/sh\nprintf '%s\\n' "$1" >> '${record}'\n`);
    chmodSync(join(dir, "xdg-open"), 0o755);
  }
  return {
    dir,
    record,
    env: { ...process.env, PATH: `${dir}${delimiter}${process.env.PATH ?? ""}` },
    cleanup: () => rmSync(dir, { recursive: true, force: true }),
  };
}

async function browserCycle() {
  if (process.platform === "win32") {
    return "not-run: no cross-platform instrumented launcher for rundll32";
  }
  const shim = createBrowserShim();
  try {
    const port = await freePort();
    const run = start(port, { noBrowser: false, env: shim.env });
    const url = await waitForReady(run, Date.now() + timeout * 1000);
    let opened = "";
    for (let attempt = 0; attempt < 20 && !opened; attempt++) {
      if (existsSync(shim.record)) opened = readFileSync(shim.record, "utf8");
      if (!opened) await sleep(250);
    }
    const lines = opened.split("\n").filter((line) => line.trim() !== "");
    if (lines.length !== 1) throw new Error(`the browser launcher ran ${lines.length} times; expected once`);
    if (lines[0].trim() !== url) throw new Error(`the browser received ${lines[0].trim()}; expected ${url}`);
    const result = await stop(run);
    if (process.platform !== "win32" && result.code !== 0) {
      throw new Error(`lps dev exited with ${result.code} after SIGINT`);
    }
    await assertPortReleased(url);
    return "ok: instrumented launcher";
  } finally {
    shim.cleanup();
  }
}

async function main() {
  const blockerPort = await freePort();
  const blocker = createServer((socket) => socket.end("busy"));
  await listen(blocker, blockerPort);
  let first;
  try {
    first = await runCycle({ noBrowser: true, port: blockerPort, env: process.env, expectBusy: blockerPort });
    if (!blocker.listening) throw new Error("lps dev killed the foreign listener");
  } finally {
    blocker.close();
  }
  if (!first) throw new Error("the busy-port cycle produced no result");

  let browser = null;
  if (browserShim) {
    browser = await browserCycle();
  }
  let backend = "";
  try {
    backend = JSON.parse(readFileSync(join(target, "starter.json"), "utf8")).backend ?? "";
  } catch {}
  console.log(JSON.stringify({ status: "ok", platform: process.platform, backend, port: first.url, browser }));
}

main().catch(async (error) => {
  if (current && current.exitCode === null) {
    forceKill(current);
  }
  console.error(`dev-loop-check: ${error.message}`);
  console.error(currentOutput.slice(-4000));
  process.exit(1);
});
