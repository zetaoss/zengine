// Checks the menus against the MediaWiki in a zengine image: node hack/check-menu.mjs <image>
//
// The skin builds its menus from links MediaWiki provides ("toolbox.upload") and skips a missing one without
// an error, so a link that a MediaWiki upgrade moves or renames just disappears. This installs the image's
// MediaWiki on SQLite in a throwaway container, with ZetaSkin from the working tree, and fails when
//   - MediaWiki provides a link the skin asks for in none of the states dump.php sets up, or
//   - a special page linked by path (/wiki/특수:...) in either user menu does not exist.
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const SKIN = "mwz/skins/ZetaSkin";
const SKIN_MENUS = [`${SKIN}/svelte/src/components/UserMenu.svelte`, `${SKIN}/svelte/src/components/PageMenu.svelte`];
const STATIC_MENUS = [SKIN_MENUS[0], "svelte/src/lib/components/navbar/UserMenu.svelte"];

// find returns { match: [files] } for the first group of every match of re in the files.
function find(files, re) {
  const found = {};
  for (const file of files) {
    for (const [, match] of readFileSync(resolve(ROOT, file), "utf8").matchAll(re)) (found[match] ??= new Set()).add(file);
  }
  if (!Object.keys(found).length) throw new Error(`no match for ${re} in ${files.join(", ")}; update hack/check-menu.mjs`);
  return found;
}

const image = process.argv[2];
if (!image) {
  console.error("usage: node hack/check-menu.mjs <image>");
  process.exit(2);
}

const links = find(SKIN_MENUS, /'((?:actions|namespaces|toolbox|usermenu|views)\.[\w-]+)'/g);
const specialPages = find(STATIC_MENUS, /['"`]\/wiki\/(특수:[^'"`?#]+)/g);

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
let dump;
try {
  if (result.status !== 0) throw new Error(result.error?.message ?? `docker run exited with ${result.status}`);
  dump = JSON.parse(result.stdout);
} catch (err) {
  console.error(`${result.stderr ?? ""}${result.stdout ?? ""}\n❌ cannot read the menus from MediaWiki: ${err.message}`);
  process.exit(1);
}

const provided = new Set(
  Object.values(dump.menus).flatMap((menu) => Object.entries(menu).flatMap(([group, keys]) => keys.map((key) => `${group}.${key}`))),
);
const problems = [
  ...Object.keys(links)
    .filter((link) => !provided.has(link))
    .map((link) => `MediaWiki does not provide ${link} (${[...links[link]].join(", ")})`),
  ...Object.keys(specialPages)
    .filter((page) => !dump.specialPages[page])
    .map((page) => `no such special page: ${page} (${[...specialPages[page]].join(", ")})`),
];
if (problems.length) {
  for (const problem of problems) console.error(`❌ ${problem}`);
  console.error(`\nMediaWiki provides: ${[...provided].sort().join(", ")}`);
  process.exit(1);
}
console.log(`✅ menus: ${Object.keys(links).length} links and ${Object.keys(specialPages).length} special pages match MediaWiki`);
