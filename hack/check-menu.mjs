// Checks the skin and main navbar menus against a committed MediaWiki fixture (`hack/check-menu/fixture.json`).
//
// The skin builds its menus from links MediaWiki provides ("toolbox.upload") and skips a missing one without
// an error, so a link that a MediaWiki upgrade moves or renames just disappears. Instead of running MediaWiki
// on every PR build, `make menu-fixture` generates `hack/check-menu/fixture.json` from the `base` image with
// an inputHash of the MediaWiki/skin/settings inputs; `checks` fails if that hash is stale or links diverge.
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const FIXTURE_PATH = resolve(ROOT, "hack/check-menu/fixture.json");
const SKIN = "mwz/skins/ZetaSkin";
const SKIN_MENUS = [`${SKIN}/svelte/src/components/UserMenu.svelte`, `${SKIN}/svelte/src/components/PageMenu.svelte`];
const STATIC_MENUS = [SKIN_MENUS[0], "svelte/src/lib/components/navbar/UserMenu.svelte"];

// The links each state set up by dump.php must have. Every link the skin asks for belongs in the states whose
// readers should see it, so that one lost for ordinary users does not pass because administrators still have it.
const PAGE = ["views.history", "toolbox.print", "toolbox.permalink", "toolbox.info"];
const USER = ["userpage", "mytalk", "preferences", "watchlist", "mycontris", "logout"].map((key) => `usermenu.${key}`);
const EXPECTED = {
  anon: [...PAGE, "usermenu.login", "usermenu.createaccount"],
  user: [...PAGE, ...USER, "toolbox.upload", "actions.watch"],
  "user, watched page": [...PAGE, ...USER, "toolbox.upload", "actions.unwatch"],
  admin: [...PAGE, ...USER, "toolbox.upload", "actions.watch", "actions.delete", "actions.move", "actions.protect"],
  "admin, protected page": ["actions.unprotect"],
};

// find returns { match: [files] } for the first group of every match of re in the files.
function find(files, re) {
  const found = {};
  for (const file of files) {
    for (const [, match] of readFileSync(resolve(ROOT, file), "utf8").matchAll(re)) (found[match] ??= new Set()).add(file);
  }
  if (!Object.keys(found).length) throw new Error(`no match for ${re} in ${files.join(", ")}; update hack/check-menu.mjs`);
  return found;
}

function hashFiles(hash, path) {
  if (!existsSync(path)) return;
  const stat = statSync(path);
  if (stat.isFile()) {
    hash.update(`${path.slice(ROOT.length + 1)}\0`);
    hash.update(readFileSync(path));
    hash.update("\0");
    return;
  }
  if (!stat.isDirectory()) return;
  for (const entry of readdirSync(path, { withFileTypes: true }).sort((a, b) => (a.name < b.name ? -1 : a.name > b.name ? 1 : 0))) {
    hashFiles(hash, resolve(path, entry.name));
  }
}

function normalizeSpecialPage(name) {
  const [page] = name.split("/");
  return page.replace(/[\s_]+/g, " ").trim().toLowerCase();
}

// computeInputHash fingerprints the MediaWiki, skin PHP, settings, and dumper inputs that determine fixture.json,
// ignoring unrelated Dockerfile lines (e.g. nginx or Go/Node stages).
function computeInputHash() {
  const hash = createHash("sha256");
  const lines = readFileSync(resolve(ROOT, "Dockerfile"), "utf8")
    .split("\n")
    .map((line) => line.trim());
  const baseFromLines = lines.filter((line) => /^FROM\s+.*\s+AS\s+base\b/i.test(line));
  if (!baseFromLines.length || baseFromLines.some((line) => !/@sha256:[0-9a-f]{64}\b/.test(line))) {
    console.error("❌ Dockerfile base image must be pinned by @sha256 digest so menu fixture staleness is detectable");
    process.exit(1);
  }
  const baseLines = lines
    .filter((line) => /^FROM\s+.*\s+AS\s+base\b|^ENV\s+MEDIAWIKI_/i.test(line))
    .join("\n");
  hash.update(`Dockerfile:base\0${baseLines}\0`);
  hash.update(`dumpFromImage\0${dumpFromImage.toString()}\0`);
  for (const rel of [
    "mwz/patches",
    "mwz/settings/BaseSettings.php",
    `${SKIN}/skin.json`,
    `${SKIN}/includes`,
    "hack/check-menu/dump.php",
    "hack/check-menu/LocalSettings.php",
  ]) {
    hashFiles(hash, resolve(ROOT, rel));
  }
  return hash.digest("hex");
}

function dumpFromImage(image) {
  const script = `
ip="\${MW_INSTALL_PATH:-/var/www/html}"
export MW_INSTALL_PATH="$ip"
export MW_CONFIG_FILE=/tmp/check-menu/LocalSettings.php
mkdir -p /tmp/check-menu
ln -sfn /check-menu-base-settings "$ip/BaseSettings.php"
ln -sfn /check-menu-skin "$ip/skins/ZetaSkin"
cd "$ip"
php maintenance/run.php install --dbtype sqlite --dbname menu --dbpath /tmp/check-menu --confpath /tmp/check-menu \
  --server http://localhost --pass "$(head -c 16 /dev/urandom | base64)" check-menu Admin >&2
cp /check-menu/LocalSettings.php "$MW_CONFIG_FILE"
php /check-menu/dump.php
`;
  const result = spawnSync(
    "docker",
    [
      "run", "--rm", "--network", "none", "--entrypoint", "bash",
      "-v", `${ROOT}/hack/check-menu:/check-menu:ro`,
      "-v", `${ROOT}/${SKIN}:/check-menu-skin:ro`,
      "-v", `${ROOT}/mwz/settings/BaseSettings.php:/check-menu-base-settings:ro`,
      image, "-euo", "pipefail", "-c", script,
    ],
    { encoding: "utf8" },
  );
  if (result.status !== 0) {
    console.error(`${result.stderr ?? ""}${result.stdout ?? ""}\n❌ cannot dump menus from MediaWiki: ${result.error?.message ?? `docker run exited with ${result.status}`}`);
    process.exit(1);
  }
  try {
    return JSON.parse(result.stdout);
  } catch (err) {
    console.error(`${result.stderr ?? ""}${result.stdout ?? ""}\n❌ invalid JSON from dump.php: ${err.message}`);
    process.exit(1);
  }
}

const [arg1, arg2] = process.argv.slice(2);
const inputHash = computeInputHash();

if (arg1 === "--update") {
  if (!arg2) {
    console.error("usage: node hack/check-menu.mjs [--update <base-image>]");
    process.exit(2);
  }
  const dumped = dumpFromImage(arg2);
  const fixture = { inputHash, menus: dumped.menus, specialPages: dumped.specialPages };
  mkdirSync(dirname(FIXTURE_PATH), { recursive: true });
  writeFileSync(FIXTURE_PATH, `${JSON.stringify(fixture, null, 2)}\n`);
  console.log(`📝 updated ${FIXTURE_PATH.slice(ROOT.length + 1)} (${Object.keys(dumped.specialPages).length} special pages)`);
} else if (arg1) {
  console.error("usage: node hack/check-menu.mjs [--update <base-image>]");
  process.exit(2);
}

if (!existsSync(FIXTURE_PATH)) {
  console.error("❌ hack/check-menu/fixture.json is missing; run: make menu-fixture");
  process.exit(1);
}

const fixture = JSON.parse(readFileSync(FIXTURE_PATH, "utf8"));
if (fixture.inputHash !== inputHash) {
  console.error("❌ hack/check-menu/fixture.json is out of date (MediaWiki base, patches, BaseSettings.php, or ZetaSkin PHP changed); run: make menu-fixture");
  process.exit(1);
}

const links = find(SKIN_MENUS, /'((?:actions|namespaces|toolbox|usermenu|views)\.[\w-]+)'/g);
const specialPages = find(STATIC_MENUS, /['"`]\/wiki\/(특수:[^'"`?#]+)/g);

const provided = Object.fromEntries(
  Object.entries(fixture.menus).map(([state, menu]) => [
    state,
    Object.entries(menu).flatMap(([group, keys]) => keys.map((key) => `${group}.${key}`)),
  ]),
);
const expected = new Set(Object.values(EXPECTED).flat());
const specialPageSet = new Set(Object.keys(fixture.specialPages).map(normalizeSpecialPage));
const problems = [
  ...Object.entries(EXPECTED).flatMap(([state, keys]) =>
    keys.filter((link) => !provided[state]?.includes(link)).map((link) => `${state}: MediaWiki does not provide ${link}`),
  ),
  ...Object.keys(links)
    .filter((link) => !expected.has(link))
    .map((link) => `${link} (${[...links[link]].join(", ")}) is in no state of EXPECTED in hack/check-menu.mjs`),
  ...[...expected].filter((link) => !links[link]).map((link) => `EXPECTED in hack/check-menu.mjs has ${link}, but the skin does not ask for it`),
  ...Object.keys(specialPages)
    .filter((page) => !specialPageSet.has(normalizeSpecialPage(page)))
    .map((page) => `no such special page: ${page} (${[...specialPages[page]].join(", ")})`),
];
if (problems.length) {
  for (const problem of problems) console.error(`❌ ${problem}`);
  console.error("\nMediaWiki provides:");
  for (const [state, keys] of Object.entries(provided)) console.error(`  ${state}: ${keys.join(", ")}`);
  process.exit(1);
}
console.log(`✅ menus: ${Object.keys(links).length} links and ${Object.keys(specialPages).length} special pages match MediaWiki fixture in ${Object.keys(EXPECTED).length} states`);
