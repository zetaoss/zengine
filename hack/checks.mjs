import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, utimesSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, relative, resolve } from "node:path";
import { spawn, spawnSync } from "node:child_process";
import { availableParallelism } from "node:os";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
// Worktrees share the .checks of the main checkout, so content that passed in one is skipped in the others.
const CACHE_DIR = process.env.CHECKS_CACHE_DIR || resolve(mainCheckout(), ".checks");
const KEPT_RESULTS = 20;
const IGNORED_DIRECTORIES = new Set([".checks", ".git", ".svelte-kit", "bin", "dist", "node_modules", "tmp", "vendor"]);

function mainCheckout() {
  const git = spawnSync("git", ["rev-parse", "--path-format=absolute", "--git-common-dir"], { cwd: ROOT, encoding: "utf8" });
  const dir = git.status === 0 ? git.stdout.trim() : "";
  return dir.endsWith("/.git") ? dirname(dir) : ROOT;
}

class CheckFailed extends Error {
  constructor(status, fix) {
    super(`exit ${status}`);
    this.status = status;
    this.fix = fix;
  }
}

// runner returns the run function of one check. Its output goes to out: the terminal for a single check, or a
// buffer printed when the check ends, so checks running in parallel do not interleave.
function runner(out) {
  const run = (command, args, { cwd = ROOT, fix } = {}) =>
    new Promise((resolvePromise, reject) => {
      out.write(`➡️  ${cwd === ROOT ? "" : `${cwd.slice(ROOT.length + 1)}: `}${command} ${args.join(" ")}\n`);
      const child = spawn(command, args, { cwd, stdio: out === process.stdout ? "inherit" : ["ignore", "pipe", "pipe"] });
      child.stdout?.on("data", (d) => out.write(d));
      child.stderr?.on("data", (d) => out.write(d));
      child.on("error", reject);
      child.on("close", (status) => (status === 0 ? resolvePromise() : reject(new CheckFailed(status ?? 1, fix))));
    });
  run.parallel = async (commands) => {
    const results = await Promise.allSettled(
      commands.map(async (command) => {
        const buffer = new Buffer();
        try {
          await runner(buffer)(...command);
        } finally {
          out.write(buffer.toString());
        }
      }),
    );
    const failed = results.find((result) => result.status === "rejected");
    if (failed) throw failed.reason;
  };
  return run;
}

async function checkExtension(run, path) {
  await run("composer", ["install", "--no-interaction", "--prefer-dist"], { cwd: resolve(ROOT, path) });
  await run("composer", ["test"], { cwd: resolve(ROOT, path), fix: `cd ${path} && composer fix` });
}

// phpFiles lists the PHP files of this repository, new ones included and dependencies excluded.
// Without -z, git escapes names such as Korean ones.
function phpFiles() {
  const git = spawnSync("git", ["ls-files", "-z", "--cached", "--others", "--exclude-standard", "*.php"], { cwd: ROOT, encoding: "utf8" });
  if (git.status !== 0) throw new Error(`git ls-files: ${git.stderr}`);
  return git.stdout.split("\0").filter((path) => path && existsSync(resolve(ROOT, path)));
}

// PHPUnit loads only the files its tests use. php -l takes several files since PHP 8.3; older versions check only the first.
async function checkPhpSyntax(run) {
  await run("php", ["-r", "exit(PHP_VERSION_ID >= 80300 ? 0 : 1);"], { fix: "install PHP 8.3 or later" });
  await run("php", ["-l", ...phpFiles().map((path) => `./${path}`)]);
}

async function checkMainSvelte(run) {
  await run("node", ["hack/svelte-common-deps.mjs"]);
  await run("node", ["hack/check-shared.mjs"]);
  await checkSvelteProject(run, "svelte", "check:types", ["exec", "svelte-kit", "sync"]);
}

// The type check stands in for a build: the docker-build job builds both apps for the image anyway.
async function checkSvelteProject(run, path, typeCheck, prepare) {
  const cwd = resolve(ROOT, path);
  const fix = `pnpm -C ${path} format:fix`;
  await run("pnpm", ["install", "--frozen-lockfile"], { cwd });
  await run("pnpm", ["peers", "check"], { cwd, fix });
  if (prepare) await run("pnpm", prepare, { cwd });
  await run.parallel([
    ["pnpm", ["lint"], { cwd, fix }],
    ["pnpm", [typeCheck], { cwd }],
    ["pnpm", ["test:unit", "--run"], { cwd }],
  ]);
}

// golangci-lint type-checks every package and the docker-build job builds the binaries, so there is no go build.
async function checkGoapp(run) {
  const cwd = resolve(ROOT, "goapp");
  await run("make", ["lint"], { cwd });
  // Go's own test cache ignores changes to files outside goapp, such as the Svelte routes a test reads.
  await run("go", ["test", "-count=1", "./..."], { cwd });
}

// mwz/extensions.yaml is valid and mwz/extensions.lock matches it.
async function checkMwExtensions(run) {
  await run("pnpm", ["-C", "hack", "install", "--frozen-lockfile"]);
  await run("node", ["hack/extensions.mjs", "check"], { fix: "make extensions-lock" });
}

// Skin and navbar menus match the committed MediaWiki menu fixture, and the fixture is up to date.
async function checkMenu(run) {
  await run("node", ["hack/check-menu.mjs"]);
}

async function checkRelease(run) {
  await run("node", ["--test", "hack/release.test.mjs"]);
}

// group names the CI job that runs a check (pull-request.yml), so each job sets up only its own tools.
const cachedChecks = [
  { name: "check-mw-extensions", group: "svelte", paths: ["mwz/extensions.yaml", "mwz/extensions.lock", "hack/extensions.mjs", "hack/package.json", "hack/pnpm-lock.yaml"], action: checkMwExtensions },
  { name: "check-menu", group: "svelte", paths: ["Dockerfile", "mwz/patches", "mwz/settings/BaseSettings.php", "mwz/skins/ZetaSkin", "svelte/src/lib/components/navbar/UserMenu.svelte", "hack/check-menu", "hack/check-menu.mjs"], action: checkMenu },
  { name: "check-release", group: "svelte", paths: ["hack/release.mjs", "hack/release.test.mjs"], action: checkRelease },
  { name: "check-php-syntax", group: "php", paths: phpFiles, action: checkPhpSyntax },
  { name: "check-extension", group: "php", paths: ["mwz/extensions/ZetaExtension"], action: (run) => checkExtension(run, "mwz/extensions/ZetaExtension") },
  { name: "check-skin", group: "php", paths: ["mwz/skins/ZetaSkin"], action: (run) => checkExtension(run, "mwz/skins/ZetaSkin") },
  { name: "check-main-svelte", group: "svelte", paths: ["svelte", "mwz/skins/ZetaSkin/svelte/src", "mwz/skins/ZetaSkin/svelte/package.json", "hack/svelte-common-deps.mjs", "hack/check-shared.mjs", "pnpm-lock.yaml", "package.json"], action: checkMainSvelte },
  { name: "check-skin-svelte", group: "svelte", paths: ["mwz/skins/ZetaSkin/svelte", "svelte/src/shared", "pnpm-lock.yaml", "package.json"], action: (run) => checkSvelteProject(run, "mwz/skins/ZetaSkin/svelte", "type-check") },
  { name: "check-goapp", group: "goapp", paths: ["goapp", ".golangci.yml", "svelte/src/routes"], action: checkGoapp },
];

const checksByName = new Map(cachedChecks.map((check) => [check.name, check]));

function toolVersion(command, args) {
  const result = spawnSync(command, args, { encoding: "utf8" });
  return result.status === 0 ? result.stdout.trim() : "";
}

const toolVersions = [["node", ["-v"]], ["pnpm", ["-v"]], ["php", ["-v"]], ["go", ["version"]]]
  .map(([command, args]) => `${command}=${toolVersion(command, args)}\n`)
  .join("");

function hashPath(hash, path) {
  if (!existsSync(path)) return;
  const stat = statSync(path);
  if (stat.isFile()) {
    // The executable bits count for every file, because minus-x checks them.
    hash.update(`${relative(ROOT, path)}\0${stat.mode & 0o111}\0`);
    if (!path.endsWith(".md")) hash.update(readFileSync(path));
    return;
  }
  if (!stat.isDirectory()) return;

  for (const entry of readdirSync(path, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name))) {
    if (entry.isDirectory() && IGNORED_DIRECTORIES.has(entry.name)) continue;
    hashPath(hash, resolve(path, entry.name));
  }
}

function cacheKey(check) {
  const hash = createHash("sha256");
  hash.update(`check=${check.name}\n`);
  hash.update(toolVersions);
  hashPath(hash, resolve(ROOT, "Makefile"));
  hashPath(hash, resolve(ROOT, "hack/checks.mjs"));
  for (const path of typeof check.paths === "function" ? check.paths() : check.paths) hashPath(hash, resolve(ROOT, path));
  return hash.digest("hex");
}

// Buffer collects a check's output while it runs in parallel with others.
class Buffer {
  chunks = [];
  write(d) {
    this.chunks.push(typeof d === "string" ? d : d.toString());
  }
  toString() {
    return this.chunks.join("");
  }
}

// recordPass marks the inputs of a check as passed and drops its least recently used marks.
function recordPass(dir, key) {
  mkdirSync(dir, { recursive: true });
  writeFileSync(resolve(dir, key), "");
  const marks = readdirSync(dir).map((name) => ({ path: resolve(dir, name), used: statSync(resolve(dir, name), { throwIfNoEntry: false })?.mtimeMs ?? 0 }));
  for (const { path } of marks.sort((a, b) => b.used - a.used).slice(KEPT_RESULTS)) rmSync(path, { force: true });
}

// passedBefore reports whether the inputs have a mark, and renews it. Another worktree may drop the mark at any time.
function passedBefore(path) {
  const now = new Date();
  try {
    utimesSync(path, now, now);
    return true;
  } catch (err) {
    if (err.code === "ENOENT") return false;
    throw err;
  }
}

// runOne runs a check unless it already passed with the same inputs, and returns its result.
async function runOne(check, useCache, out) {
  const dir = resolve(CACHE_DIR, check.name);
  const key = useCache ? cacheKey(check) : "";
  if (useCache && passedBefore(resolve(dir, key))) return { check, skipped: true };
  const started = Date.now();
  try {
    await check.action(runner(out));
  } catch (err) {
    return { check, err, seconds: (Date.now() - started) / 1000 };
  }
  // Files edited during the check may not be the ones that passed.
  if (useCache && cacheKey(check) === key) recordPass(dir, key);
  return { check, seconds: (Date.now() - started) / 1000 };
}

// runAll runs the checks, or those of one group, in parallel, CHECKS_JOBS at a time (default: the CPU count),
// printing each one's output when it ends, and fails after all of them if any failed.
async function runAll(useCache, group) {
  const jobs = Number(process.env.CHECKS_JOBS) || availableParallelism();
  const selected = group ? cachedChecks.filter((check) => check.group === group) : cachedChecks;
  if (!selected.length) throw new Error(`Unknown check group: ${group}`);
  const queue = [...selected];
  const failed = [];
  const worker = async () => {
    for (let check = queue.shift(); check; check = queue.shift()) {
      const out = new Buffer();
      const result = await runOne(check, useCache, out);
      if (result.skipped) {
        console.log(`⏭️  ${check.name}: passed before with the same files, skip`);
        continue;
      }
      const mark = result.err ? "❌" : "✔️ ";
      console.log(`\n${mark} ${check.name} (${result.seconds.toFixed(1)}s)\n${out}`);
      if (result.err) failed.push(result);
    }
  };
  await Promise.all(Array.from({ length: Math.min(jobs, selected.length) }, worker));
  if (failed.length) {
    for (const { check, err } of failed) {
      console.log(`❌  ${check.name} failed: ${err.message}`);
      if (err.fix) console.log(`\n💡 This might be fixed with:\n\n   ${err.fix}\n`);
    }
    process.exit(1);
  }
  console.log(`✅  All checks passed${useCache ? "" : " (no cache)"}`);
}

// runDirect runs checks one after another with their output on the terminal, for make check-<name>.
async function runDirect(...checks) {
  const run = runner(process.stdout);
  for (const check of checks) {
    try {
      await check.action(run);
    } catch (err) {
      if (err.fix) console.log(`\n💡 This might be fixed with:\n\n   ${err.fix}\n`);
      process.exit(err.status ?? 1);
    }
  }
}

function clearCache() {
  console.log(`🧹 clear cache: ${CACHE_DIR}`);
  rmSync(CACHE_DIR, { recursive: true, force: true });
}

// checks [--no-cache] [--group php|svelte|goapp]
const [target = "checks", ...options] = process.argv.slice(2);
if (target === "checks") {
  const groupAt = options.indexOf("--group");
  await runAll(!options.includes("--no-cache"), groupAt >= 0 ? options[groupAt + 1] : undefined);
} else if (target === "clear") {
  clearCache();
} else if (target === "check-php") {
  await runDirect(checksByName.get("check-php-syntax"), checksByName.get("check-extension"), checksByName.get("check-skin"));
} else if (target === "check-svelte") {
  await runDirect(checksByName.get("check-main-svelte"), checksByName.get("check-skin-svelte"));
} else if (checksByName.has(target)) {
  await runDirect(checksByName.get(target));
} else {
  throw new Error(`Unknown check target: ${target}`);
}
