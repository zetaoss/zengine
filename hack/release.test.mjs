import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

import { mergedPulls, nextTag, plan, publish, retry } from "./release.mjs";

function setup(t) {
  const root = mkdtempSync(join(tmpdir(), "release-test-"));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const env = { ...process.env, GIT_CONFIG_GLOBAL: "/dev/null", GIT_CONFIG_SYSTEM: "/dev/null",
    GIT_AUTHOR_NAME: "t", GIT_AUTHOR_EMAIL: "t@example.com", GIT_COMMITTER_NAME: "t", GIT_COMMITTER_EMAIL: "t@example.com" };
  const run = (cwd, args) => execFileSync("git", args, { cwd, env, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] }).trim();
  const work = join(root, "work");
  run(root, ["init", "-q", "--bare", "origin.git"]);
  run(root, ["init", "-q", "-b", "main", work]);
  const git = (...args) => run(work, args);
  git("remote", "add", "origin", join(root, "origin.git"));
  const images = {};
  const releases = new Set();
  const pulls = {};
  const push = () => git("push", "-q", "--tags", "origin", "main");
  const commit = (subject, labels) => {
    git("commit", "-q", "--allow-empty", "-m", subject);
    const sha = git("rev-parse", "HEAD");
    if (labels) pulls[sha] = [{ labels: labels.map((name) => ({ name })) }];
    push();
    return sha;
  };
  const release = (sha, tag) => {
    git("tag", tag, sha);
    push();
    images[tag] = { digest: `sha256:${sha}`, revision: sha };
    releases.add(tag);
  };
  const deps = {
    git,
    pullsOf: async (sha) => pulls[sha] ?? [],
    imageOf: async (tag) => images[tag] ?? null,
    releaseExists: async (tag) => releases.has(tag),
    createRelease: async (tag, sha) => {
      if (!git("tag", "--list", tag)) git("tag", tag, sha);
      push();
      releases.add(tag);
    },
  };
  const build = (sha, tag) => (images[tag] = { digest: `sha256:${sha}-${tag}`, revision: sha }).digest;
  return { git, commit, release, build, push, deps, images, releases, pulls };
}

test("next version", () => {
  assert.equal(nextTag("v0.11.9", false), "v0.11.10");
  assert.equal(nextTag("v0.11.81", false), "v0.11.82");
  assert.equal(nextTag("v0.11.82", true), "v0.12.0");
});

test("patch by default, compared by number, ignoring other tag formats", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.9");
  s.release(s.commit("b"), "v0.11.10");
  for (const tag of ["v1.0.0", "v0.99", "v0.11.99-rc1", "v0.x"]) s.git("tag", tag);
  const sha = s.commit("c (#3)", []);
  assert.deepEqual(await plan(s.deps, sha), { tag: "v0.11.11", build: true, release: true });
});

test("minor label, also from a skipped release or a docs pull request before this commit", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.82");
  s.commit("docs or cancelled (#2)", ["minor"]);
  const sha = s.commit("c (#3)", ["bug"]);
  assert.equal((await plan(s.deps, sha)).tag, "v0.12.0");
});

test("a minor label from before the latest release does not count", async (t) => {
  const s = setup(t);
  s.release(s.commit("a (#1)", ["minor"]), "v0.12.0");
  assert.equal((await plan(s.deps, s.commit("b (#2)", []))).tag, "v0.12.1");
});

test("a direct push without a pull request is a patch", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.1");
  assert.equal((await plan(s.deps, s.commit("direct"))).tag, "v0.11.2");
});

test("only main's own commits are looked up when a merge commit comes in", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.1");
  s.git("checkout", "-q", "-b", "side");
  s.git("commit", "-q", "--allow-empty", "-m", "side");
  const side = s.git("rev-parse", "HEAD");
  s.git("checkout", "-q", "main");
  s.commit("b (#2)", []);
  s.git("merge", "-q", "--no-ff", "-m", "merge", "side");
  s.push();
  const asked = [];
  const pullsOf = async (sha) => { asked.push(sha); return []; };
  assert.equal((await plan({ ...s.deps, pullsOf }, s.git("rev-parse", "HEAD"))).tag, "v0.11.2");
  assert.equal(asked.length, 2);
  assert.ok(!asked.includes(side));
});

test("label lookup errors and a repository without tags fail", async (t) => {
  const s = setup(t);
  const first = s.commit("a");
  await assert.rejects(plan(s.deps, first), /no v0\.x\.y tag/);
  s.release(first, "v0.11.1");
  const sha = s.commit("b (#2)");
  const pullsOf = async () => { throw new Error("GitHub API error"); };
  await assert.rejects(plan({ ...s.deps, pullsOf }, sha), /GitHub API error/);
});

test("a rerun of an older commit fails, released or not", async (t) => {
  const s = setup(t);
  const old = s.commit("a");
  s.release(old, "v0.11.1");
  const failed = s.commit("b (#2)", []);
  s.release(s.commit("c (#3)", []), "v0.11.2");
  await assert.rejects(plan(s.deps, old), /not an ancestor/);
  await assert.rejects(plan(s.deps, failed), /not an ancestor/);
});

test("the next tag exists on another branch", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.1");
  s.git("checkout", "-q", "-b", "other");
  s.git("commit", "-q", "--allow-empty", "-m", "other");
  s.git("tag", "v0.11.2");
  s.git("checkout", "-q", "main");
  const sha = s.commit("b (#2)", []);
  await assert.rejects(plan(s.deps, sha), /v0\.11\.2 already exists/);
});

test("rerunning the latest release", async (t) => {
  const s = setup(t);
  const sha = s.commit("a");
  s.release(sha, "v0.11.1");
  assert.deepEqual(await plan(s.deps, sha), { tag: "v0.11.1", build: false, release: false });
  s.releases.clear();
  assert.deepEqual(await plan(s.deps, sha), { tag: "v0.11.1", build: false, release: true });
  assert.equal(await publish(s.deps, { sha, tag: "v0.11.1", build: false, digest: "" }), true);
  s.releases.clear();
  s.images["v0.11.1"].revision = "other";
  await assert.rejects(plan(s.deps, sha), /built from other/);
  s.releases.add("v0.11.1");
  await assert.rejects(plan(s.deps, sha), /built from other/);
  delete s.images["v0.11.1"];
  await assert.rejects(plan(s.deps, sha), /image is missing/);
  s.releases.clear();
  assert.deepEqual(await plan(s.deps, sha), { tag: "v0.11.1", build: true, release: true });
  const imageOf = async () => { throw new Error("registry error"); };
  await assert.rejects(plan({ ...s.deps, imageOf }, sha), /registry error/);
});

test("publish creates the tag, reuses it on the same commit, refuses another commit", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.1");
  const sha = s.commit("b (#2)", []);
  const { tag } = await plan(s.deps, sha);
  const digest = s.build(sha, tag);
  assert.equal(await publish(s.deps, { sha, tag, build: true, digest }), true);
  assert.equal(s.git("rev-parse", `${tag}^{commit}`), sha);
  assert.equal(await publish(s.deps, { sha, tag, build: true, digest }), false);
  s.releases.delete(tag);
  assert.equal(await publish(s.deps, { sha, tag, build: true, digest }), true);
  const next = s.commit("c (#3)", []);
  await assert.rejects(publish(s.deps, { sha: next, tag, build: true, digest }), /already exists/);
});

test("two commits build the same version, then only the first one's publish is rerun", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.81");
  const a = s.commit("b (#2)", []);
  const planA = await plan(s.deps, a);
  const digestA = s.build(a, planA.tag);
  const b = s.commit("c (#3)", []);
  const planB = await plan(s.deps, b);
  assert.equal(planB.tag, planA.tag);
  s.build(b, planB.tag);
  await assert.rejects(publish(s.deps, { sha: a, tag: planA.tag, build: true, digest: digestA }), /rerun all jobs/);
  assert.equal(s.git("tag", "--list", planA.tag), "");
});

test("a commit never gets two versions", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.81");
  const sha = s.commit("b (#2)", []);
  const first = await plan(s.deps, sha);
  const digest = s.build(sha, first.tag);
  s.pulls[sha] = [{ labels: [{ name: "minor" }] }];
  const second = await plan(s.deps, sha);
  assert.equal(second.tag, "v0.12.0");
  await publish(s.deps, { sha, tag: second.tag, build: true, digest: s.build(sha, second.tag) });
  await assert.rejects(publish(s.deps, { sha, tag: first.tag, build: true, digest }), /already released as v0\.12\.0/);
});

test("a built image needs its digest", async (t) => {
  const s = setup(t);
  s.release(s.commit("a"), "v0.11.1");
  const sha = s.commit("b (#2)", []);
  s.build(sha, "v0.11.2");
  for (const digest of ["", undefined]) {
    await assert.rejects(publish(s.deps, { sha, tag: "v0.11.2", build: true, digest }), /digest is missing/);
  }
  assert.equal(s.git("tag", "--list", "v0.11.2"), "");
});

test("merged pull requests of a commit", async () => {
  const pull = { number: 5, merged_at: "x", merge_commit_sha: "a", labels: [] };
  const find = async (subject, lists, byNumber = {}) => {
    const calls = { list: 0, get: 0 };
    const listPulls = async () => lists[Math.min(calls.list++, lists.length - 1)];
    const getPull = async (number) => { calls.get++; return byNumber[number] ?? null; };
    return { found: await mergedPulls({ listPulls, getPull }, "a", subject, { delay: 0 }), calls };
  };
  const others = [{ ...pull, merged_at: null }, { ...pull, merge_commit_sha: "b" }];

  assert.deepEqual(await find("x (#5)", [[pull, ...others]]), { found: [pull], calls: { list: 1, get: 0 } });
  assert.deepEqual(await find("edited title", [[], others, [pull]]), { found: [pull], calls: { list: 3, get: 0 } });
  assert.deepEqual(await find("x (#5)", [[]], { 5: pull }), { found: [pull], calls: { list: 4, get: 1 } });
  assert.deepEqual(await find("direct (#5)", [[]], { 5: others[1] }), { found: [], calls: { list: 4, get: 1 } });
  assert.deepEqual(await find("direct (#9)", [[]]), { found: [], calls: { list: 4, get: 1 } });
  assert.deepEqual(await find("direct", [[]]), { found: [], calls: { list: 4, get: 0 } });

  const down = async () => { throw new Error("down"); };
  await assert.rejects(mergedPulls({ listPulls: down }, "a", "x", { delay: 0 }), /down/);
  await assert.rejects(mergedPulls({ listPulls: async () => [], getPull: down }, "a", "x (#5)", { delay: 0 }), /down/);
});

test("retry gives up with the last error", async () => {
  let calls = 0;
  assert.equal(await retry(() => { if (++calls < 3) throw new Error("x"); return "ok"; }, { delay: 0 }), "ok");
  await assert.rejects(retry(() => { throw new Error("down"); }, { attempts: 2, delay: 0 }), /down/);
});
