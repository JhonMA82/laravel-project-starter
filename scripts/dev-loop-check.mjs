// Cross-platform acceptance harness for `lps dev`.
//
// It starts the real development runner, waits for the readiness line and the
// HTTP app, checks the frontend route, then stops the process:
//   - Unix: SIGINT to lps, which must stop its own process group and exit 0.
//   - Windows: taskkill /T (Windows has no SIGINT equivalent for a native
//     process tree); the check proves the tree is gone and the port is free.
// A visual browser check is intentionally out of scope: it needs a graphical
// session. The Linux unit test covers the order "ready, then open once".
import { spawn, execFile, execFileSync } from "node:child_process";
import { setTimeout as sleep } from "node:timers/promises";
import process from "node:process";

function arg(name, fallback = "") {
  const index = process.argv.indexOf(name);
  return index >= 0 && process.argv[index + 1] ? process.argv[index + 1] : fallback;
}

const binary = arg("--binary");
const target = arg("--target");
const timeout = Number(arg("--timeout-seconds", "300"));
if (!binary || !target) {
  console.error("usage: node scripts/dev-loop-check.mjs --binary ./lps --target app [--timeout-seconds 300]");
  process.exit(2);
}

const child = spawn(binary, ["dev", "--target", target, "--no-browser", "--timeout", `${timeout}s`], {
  stdio: ["ignore", "pipe", "pipe"],
  windowsHide: true,
});

let output = "";
let readyURL = "";
const onChunk = (chunk) => {
  const text = chunk.toString();
  output += text;
  process.stdout.write(text);
  const match = text.match(/Application ready at (http:\/\/\S+)/);
  if (match && !readyURL) readyURL = match[1];
};
child.stdout.on("data", onChunk);
child.stderr.on("data", onChunk);

const exited = new Promise((resolve) => {
  child.on("exit", (code, signal) => resolve({ code, signal }));
});

async function waitForReady(deadline) {
  while (Date.now() < deadline) {
    if (readyURL) return readyURL;
    if (child.exitCode !== null) throw new Error(`lps dev exited before readiness (${child.exitCode})`);
    await sleep(500);
  }
  throw new Error(`no readiness line within ${timeout}s`);
}

async function get(url) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 5000);
  try {
    const response = await fetch(url, { signal: controller.signal, redirect: "manual" });
    return response.status;
  } finally {
    clearTimeout(timer);
  }
}

async function stopProcess() {
  if (child.exitCode !== null) return { code: child.exitCode, signal: null };
  if (process.platform === "win32") {
    try {
      execFileSync("taskkill", ["/PID", String(child.pid), "/T", "/F"], { stdio: "ignore" });
    } catch {
      // The process may have already exited between readiness and the stop.
    }
  } else {
    child.kill("SIGINT");
  }
  let result = await Promise.race([exited, sleep(20000).then(() => null)]);
  if (!result) {
    if (process.platform === "win32") {
      try { execFileSync("taskkill", ["/PID", String(child.pid), "/T", "/F"], { stdio: "ignore" }); } catch {}
    } else {
      child.kill("SIGKILL");
    }
    result = await Promise.race([exited, sleep(5000).then(() => null)]);
  }
  return result;
}

async function main() {
  const url = await waitForReady(Date.now() + timeout * 1000);
  let failure = null;
  try {
    const up = await get(`${url}/up`);
    const login = await get(`${url}/login`);
    if (up < 200 || up >= 400) throw new Error(`/up returned ${up}`);
    if (login < 200 || login >= 400) throw new Error(`/login returned ${login}`);
  } catch (error) {
    failure = error;
  }
  const result = await stopProcess();
  if (!result) throw new Error("lps dev did not exit after the stop request");
  if (!failure && process.platform !== "win32" && result.code !== 0) {
    throw new Error(`lps dev exited with ${result.code} after SIGINT`);
  }

  // Give the OS a moment to release the listener, then require it gone.
  await sleep(1000);
  try {
    await get(`${url}/up`);
    if (!failure) throw new Error(`the development server is still listening at ${url}`);
  } catch (error) {
    if (String(error).includes("still listening")) throw error;
  }
  if (failure) throw failure;

  console.log(JSON.stringify({ status: "ok", url, platform: process.platform, stop: process.platform === "win32" ? "taskkill" : "SIGINT" }));
}

main().catch(async (error) => {
  await stopProcess();
  console.error(`dev-loop-check: ${error.message}`);
  console.error(output.slice(-4000));
  process.exit(1);
});
