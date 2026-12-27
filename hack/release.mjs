import { execFileSync } from "node:child_process";
import { appendFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const RELEASE_TAG = /^v0\.(\d+)\.(\d+)$/;

function compareTags(a, b) {
  const [, aMinor, aPatch] = a.match(RELEASE_TAG);
  const [, bMinor, bPatch] = b.match(RELEASE_TAG);
  return aMinor - bMinor || aPatch - bPatch;
}

export function nextTag(latest, minor) {
  const [, minorPart, patchPart] = latest.match(RELEASE_TAG).map(Number);
  return minor ? `v0.${minorPart + 1}.0` : `v0.${minorPart}.${patchPart + 1}`;
}

function latestRelease(git, sha) {
  git("fetch", "--quiet", "--force", "--tags", "origin", "+refs/heads/main:refs/remotes/origin/main");
  const latest = git("tag", "--list", "v0.*", "--merged", "origin/main")
    .split("\n").filter((tag) => RELEASE_TAG.test(tag)).sort(compareTags).at(-1);
  if (!latest) throw new Error("no v0.x.y tag found on main");
  const latestSha = tagCommit(git, latest);
  if (git("merge-base", latestSha, sha) !== latestSha) {
    throw new Error(`${latest} is not an ancestor of ${sha}; a newer release exists, so this run must not release`);
  }
  return { latest, latestSha };
}

function tagCommit(git, tag) {
  return git("for-each-ref", `refs/tags/${tag}`)
    ? git("rev-parse", "--verify", `refs/tags/${tag}^{commit}`)
    : null;
}

async function hasMinorLabel({ git, pullsOf }, latest, sha) {
  const commits = git("rev-list", "--first-parent", `${latest}..${sha}`).split("\n").filter(Boolean);
  for (const commit of commits) {
    const subject = git("log", "-1", "--format=%s", commit);
    const pulls = await pullsOf(commit, subject);
    if (pulls.some((pull) => pull.labels.some((label) => label.name === "minor"))) return true;
  }
  return false;
}

function requireRevision(image, tag, sha) {
  if (image.revision !== sha) {
    throw new Error(`the image of ${tag} was built from ${image.revision ?? "an unknown commit"}, not ${sha}`);
  }
}

export async function plan(deps, sha) {
  const { git, imageOf, releaseExists } = deps;
  const { latest, latestSha } = latestRelease(git, sha);
  if (latestSha === sha) {
    const image = await imageOf(latest);
    const released = await releaseExists(latest);
    if (image) {
      requireRevision(image, latest, sha);
      return { tag: latest, build: false, release: !released };
    }
    if (released) throw new Error(`${latest} is released but its image is missing; check it by hand`);
    return { tag: latest, build: true, release: true };
  }
  const tag = nextTag(latest, await hasMinorLabel(deps, latest, sha));
  const existing = tagCommit(git, tag);
  if (existing) throw new Error(`${tag} already exists on ${existing}, outside main's releases; check it by hand`);
  return { tag, build: true, release: true };
}

export async function publish(deps, { sha, tag, build, digest }) {
  const { git, imageOf, releaseExists, createRelease } = deps;
  if (build && !digest) throw new Error(`this run built ${tag} but its image digest is missing`);
  const { latest, latestSha } = latestRelease(git, sha);
  if (latestSha === sha && latest !== tag) throw new Error(`${sha} is already released as ${latest}, not ${tag}`);
  const existing = tagCommit(git, tag);
  if (existing && existing !== sha) throw new Error(`${tag} already exists on ${existing}, not ${sha}`);
  const image = await imageOf(tag);
  if (!image) throw new Error(`the image of ${tag} is missing`);
  if (build && image.digest !== digest) {
    throw new Error(`the image of ${tag} changed since this run built it (${digest} to ${image.digest}); rerun all jobs`);
  }
  requireRevision(image, tag, sha);
  if (await releaseExists(tag)) return false;
  await createRelease(tag, sha);
  return true;
}

function exec(command, args) {
  return execFileSync(command, args, { encoding: "utf8", maxBuffer: 1 << 26, stdio: ["ignore", "pipe", "pipe"] }).trim();
}

const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

export async function retry(action, { attempts = 5, delay = 3000 } = {}) {
  for (let attempt = 1; ; attempt++) {
    try {
      return await action();
    } catch (error) {
      if (attempt >= attempts) throw error;
      await sleep(delay);
    }
  }
}

function missing(error, pattern) {
  if (pattern.test(String(error.stderr ?? ""))) return null;
  throw error;
}

export async function mergedPulls({ listPulls, getPull }, commit, subject, { attempts = 4, delay = 5000 } = {}) {
  const isMerged = (pull) => pull?.merged_at && pull.merge_commit_sha === commit;
  for (let attempt = 1; ; attempt++) {
    const merged = (await listPulls(commit)).filter(isMerged);
    if (merged.length) return merged;
    if (attempt >= attempts) break;
    await sleep(delay);
  }
  const number = subject.match(/\(#(\d+)\)$/)?.[1];
  const pull = number ? await getPull(number) : null;
  if (isMerged(pull)) return [pull];
  console.log(`no merged pull request found for ${commit}; treated as a direct push`);
  return [];
}

function realDeps(repository) {
  const image = `ghcr.io/${repository}`;
  const inspect = (tag, format) => JSON.parse(exec("docker", ["buildx", "imagetools", "inspect", `${image}:${tag}`, "--format", format]));
  const listPulls = (commit) => retry(() => JSON.parse(exec("gh", ["api", `repos/${repository}/commits/${commit}/pulls?per_page=100`])));
  const getPull = (number) => retry(() => {
    try {
      return JSON.parse(exec("gh", ["api", `repos/${repository}/pulls/${number}`]));
    } catch (error) {
      return missing(error, /HTTP 404/);
    }
  });
  return {
    git: (...args) => exec("git", args),
    pullsOf: (commit, subject) => mergedPulls({ listPulls, getPull }, commit, subject),
    imageOf: (tag) => retry(() => {
      try {
        const { digest } = inspect(tag, "{{json .Manifest}}");
        const { config } = inspect(tag, "{{json .Image}}");
        return { digest, revision: config?.Labels?.["org.opencontainers.image.revision"] };
      } catch (error) {
        return missing(error, /^ERROR: \S+: not found$/m);
      }
    }),
    releaseExists: (tag) => retry(() => {
      try {
        exec("gh", ["api", `repos/${repository}/releases/tags/${tag}`]);
        return true;
      } catch (error) {
        return missing(error, /HTTP 404/) ?? false;
      }
    }),
    createRelease: (tag, sha) => exec("gh", ["release", "create", tag, "--repo", repository, "--target", sha, "--title", tag, "--generate-notes"]),
  };
}

async function main([command]) {
  const { GITHUB_REPOSITORY, GITHUB_SHA: sha, GITHUB_OUTPUT, TAG: tag, BUILD: build, DIGEST: digest } = process.env;
  const deps = realDeps(GITHUB_REPOSITORY);
  if (command === "plan") {
    const result = await plan(deps, sha);
    console.log(result);
    if (GITHUB_OUTPUT) appendFileSync(GITHUB_OUTPUT, Object.entries(result).map(([key, value]) => `${key}=${value}\n`).join(""));
  } else if (command === "publish") {
    console.log(await publish(deps, { sha, tag, build: build === "true", digest }) ? `released ${tag}` : `${tag} is already released`);
  } else {
    throw new Error("usage: node hack/release.mjs plan|publish");
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main(process.argv.slice(2)).catch((error) => {
    console.error(`error: ${error.stderr || error.message}`);
    process.exitCode = 1;
  });
}
