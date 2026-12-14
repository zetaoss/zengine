// Checks the menus against the MediaWiki in a zengine image: node hack/check-menu.mjs <image>
//
// The skin builds its menus from links MediaWiki provides ("toolbox.upload") and skips a missing one without
// an error, so a link that a MediaWiki upgrade moves or renames just disappears. This installs the image's
// MediaWiki on SQLite in a throwaway container, with ZetaSkin from the working tree, and fails when
//   - MediaWiki does not provide a link in a state that expects it (EXPECTED),
//   - the skin asks for a link no state expects, or
//   - a special page linked by path (/wiki/특수:...) in either user menu does not exist.
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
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

const links = find(SKIN_MENUS, /'((?:actions|namespaces|toolbox|usermenu|views)\.[\w-]+)'/g);
const specialPages = find(STATIC_MENUS, /['"`]\/wiki\/(특수:[^'"`?#]+)/g);

const [arg1, arg2] = process.argv.slice(2);
if (arg1 === "--special-pages") {
  console.log(JSON.stringify(Object.keys(specialPages)));
  process.exit(0);
}

let dump;
if (arg1 === "--dump") {
  if (!arg2) {
    console.error("usage: node hack/check-menu.mjs --dump <path>");
    process.exit(2);
  }
  try {
    dump = JSON.parse(readFileSync(arg2, "utf8"));
  } catch (err) {
    console.error(`❌ cannot read the menus from ${arg2}: ${err.message}`);
    process.exit(1);
  }
} else {
  const image = arg1;
  if (!image) {
    console.error("usage: node hack/check-menu.mjs <image> | --special-pages | --dump <path>");
    process.exit(2);
  }

  const script = `
export MW_CONFIG_FILE=/tmp/check-menu/LocalSettings.php
mkdir /tmp/check-menu
cd "$MW_INSTALL_PATH"
php maintenance/run.php install --dbtype sqlite --dbname menu --dbpath /tmp/check-menu --confpath /tmp/check-menu \
  --server http://localhost --pass "$(head -c 16 /dev/urandom | base64)" check-menu Admin >&2
cp /check-menu/LocalSettings.php "$MW_CONFIG_FILE"
php /check-menu/dump.php
`;
  const result = spawnSync(
    "docker",
    [
      "run", "--rm", "-i", "--network", "none", "--entrypoint", "bash",
      "-v", `${ROOT}/hack/check-menu:/check-menu:ro`,
      "-v", `${ROOT}/${SKIN}:/app/${SKIN}:ro`,
      image, "-euo", "pipefail", "-c", script,
    ],
    { input: JSON.stringify(Object.keys(specialPages)), encoding: "utf8" },
  );
  try {
    if (result.status !== 0) throw new Error(result.error?.message ?? `docker run exited with ${result.status}`);
    dump = JSON.parse(result.stdout);
  } catch (err) {
    console.error(`${result.stderr ?? ""}${result.stdout ?? ""}\n❌ cannot read the menus from MediaWiki: ${err.message}`);
    process.exit(1);
  }
}

const provided = Object.fromEntries(
  Object.entries(dump.menus).map(([state, menu]) => [
    state,
    Object.entries(menu).flatMap(([group, keys]) => keys.map((key) => `${group}.${key}`)),
  ]),
);
const expected = new Set(Object.values(EXPECTED).flat());
const problems = [
  ...Object.entries(EXPECTED).flatMap(([state, keys]) =>
    keys.filter((link) => !provided[state]?.includes(link)).map((link) => `${state}: MediaWiki does not provide ${link}`),
  ),
  ...Object.keys(links)
    .filter((link) => !expected.has(link))
    .map((link) => `${link} (${[...links[link]].join(", ")}) is in no state of EXPECTED in hack/check-menu.mjs`),
  ...[...expected].filter((link) => !links[link]).map((link) => `EXPECTED in hack/check-menu.mjs has ${link}, but the skin does not ask for it`),
  ...Object.keys(specialPages)
    .filter((page) => !dump.specialPages[page])
    .map((page) => `no such special page: ${page} (${[...specialPages[page]].join(", ")})`),
];
if (problems.length) {
  for (const problem of problems) console.error(`❌ ${problem}`);
  console.error("\nMediaWiki provides:");
  for (const [state, keys] of Object.entries(provided)) console.error(`  ${state}: ${keys.join(", ")}`);
  process.exit(1);
}
console.log(`✅ menus: ${Object.keys(links).length} links and ${Object.keys(specialPages).length} special pages match MediaWiki in ${Object.keys(EXPECTED).length} states`);
