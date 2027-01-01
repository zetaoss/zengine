import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { appendFileSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const FILES = resolve(ROOT, "hack/runtime-test");
const NAME = "zengine-runtime-test";
const [DB, REDIS, APP] = ["db", "redis", "app"].map((part) => `${NAME}-${part}`);
const URL_BASE = process.env.RUNTIME_TEST_URL || "http://localhost:18080";
const USERNAME = "RuntimeTest";
const PASSWORD = "runtime-test-password";
const times = [];

function run(command, args, { input, check = true } = {}) {
  return new Promise((done, fail) => {
    const child = spawn(command, args, { stdio: [input === undefined ? "ignore" : "pipe", "pipe", "pipe"] });
    let output = "";
    child.stdout.on("data", (data) => (output += data));
    child.stderr.on("data", (data) => (output += data));
    child.on("error", fail);
    child.on("close", (status) => {
      if (check && status !== 0) fail(new Error(`${command} ${args.join(" ").slice(0, 200)}: exit ${status}\n${output.slice(-4000)}`));
      else done(output);
    });
    if (input !== undefined) child.stdin.end(input);
  });
}

const docker = (...args) => run("docker", args);

async function timed(kind, name, action) {
  const start = performance.now();
  let error;
  try {
    return await action();
  } catch (caught) {
    error = caught;
    throw caught;
  } finally {
    const seconds = ((performance.now() - start) / 1000).toFixed(1);
    times.push({ kind, name, seconds, ok: !error });
    console.log(`${error ? "❌" : "✅"} ${name} ${seconds}s`);
  }
}

async function until(name, seconds, probe) {
  const deadline = Date.now() + seconds * 1000;
  let last;
  while (Date.now() < deadline) {
    try {
      return await probe();
    } catch (error) {
      last = error;
      await new Promise((next) => setTimeout(next, 200));
    }
  }
  throw new Error(`${name} not ready after ${seconds}s: ${last?.message}`);
}

async function down() {
  await run("docker", ["rm", "-fv", APP, DB, REDIS], { check: false });
  await run("docker", ["network", "rm", NAME], { check: false });
}

async function up() {
  await down();
  await docker("network", "create", NAME);
  await Promise.all([
    docker("run", "-d", "--name", DB, "--network", NAME, "--network-alias", "db", "--tmpfs", "/var/lib/mysql",
      "-e", "MARIADB_ROOT_PASSWORD=root", "mariadb:10.11.15", "--skip-name-resolve", "--innodb-flush-log-at-trx-commit=0"),
    docker("run", "-d", "--name", REDIS, "--network", NAME, "--network-alias", "redis", "redis:7.0", "redis-server", "--save", ""),
  ]);
}

const startPhp = (env = {}) =>
  docker("exec", "-d", ...Object.entries(env).flatMap(([key, value]) => ["-e", `${key}=${value}`]), APP, "sh", "-c", "exec php-fpm -F -g /run/php-fpm.pid >/proc/1/fd/1 2>&1");

async function restartPhp(env) {
  await inApp("pid=$(cat /run/php-fpm.pid); kill $pid; while kill -0 $pid 2> /dev/null; do sleep 0.1; done");
  await startPhp(env);
  await until("php-fpm", 30, async () => expectEqual((await fetch(`${URL_BASE}/w/api.php?action=query&format=json`)).status, 200, "api"));
}

const inApp = (script) => docker("exec", APP, "bash", "-ec", script);
const sql = (input) => run("docker", ["exec", "-i", DB, "mariadb", "-uroot", "-proot", "--default-character-set=utf8mb4"], { input });

async function start(image) {
  const env = {
    APP_URL: URL_BASE, API_SERVER: "http://127.0.0.1", INTERNAL_SECRET_KEY: "test", LOG_LEVEL: "info",
    DB_HOST: "db", DB_USERNAME: "zengine", DB_PASSWORD: "zengine", REDIS_PERSIST_HOST: "redis", REDIS_VOLATILE_HOST: "redis",
    MW_SECRET_KEY: "0".repeat(64), MW_UPGRADE_KEY: "0".repeat(16), MW_CDN_SERVERS: "", SHELLBOX_SCORE_URL: "", SHELLBOX_SECRET_KEY: "",
    AVATAR_BASE_URL: "", GA_MEASUREMENT_ID: "", AD_CLIENT: "", AD_SLOTS: "", BOB_ENDPOINT: "",
    GOOGLE_CLIENT_ID: "test-client", GOOGLE_CLIENT_SECRET: "test-secret", GITHUB_CLIENT_ID: "test-client", GITHUB_CLIENT_SECRET: "test-secret",
    TEST_USERNAME: USERNAME, TEST_PASSWORD: PASSWORD,
  };
  await timed("setup", "database ready", () =>
    until("database", 90, () => docker("exec", DB, "healthcheck.sh", "--connect", "--innodb_initialized")));
  await sql("CREATE DATABASE zetawiki; CREATE DATABASE ldb; CREATE USER 'zengine'@'%' IDENTIFIED BY 'zengine';"
    + "GRANT ALL ON zetawiki.* TO 'zengine'@'%'; GRANT ALL ON ldb.* TO 'zengine'@'%';");
  await docker("run", "-d", "--name", APP, "--network", NAME, "-p", `127.0.0.1:${new URL(URL_BASE).port}:80`, "-v", `${FILES}:/runtime-test:ro`,
    ...Object.entries(env).flatMap(([key, value]) => ["-e", `${key}=${value}`]), "--entrypoint", "sleep", image, "infinity");
  await timed("setup", "install MediaWiki", async () => {
    await inApp("mv /app/w/LocalSettings.php /tmp/image-settings.php; bash /runtime-test/setup.sh");
    await inApp("mv /tmp/image-settings.php /app/w/LocalSettings.php; cp /runtime-test/Site*.php /app/w/");
  });
  await timed("setup", "zengine schema and migrations", async () => {
    await sql(readFileSync(resolve(ROOT, "goapp/app/database/schema.sql"), "utf8"));
    await inApp("/app/bin/tool migrate");
  });
  await timed("setup", "extension tables", () => inApp("su -s /bin/sh www-data -c 'php /app/w/maintenance/run.php update --quick'"));
  await timed("setup", "start servers", async () => {
    await startPhp();
    await docker("exec", "-d", APP, "sh", "-c", "exec /app/bin/server >/proc/1/fd/1 2>&1");
    await inApp("nginx");
    await until("server", 30, async () => {
      for (const path of ["/", "/w/api.php?action=query&format=json"]) expectEqual((await fetch(URL_BASE + path)).status, 200, path);
    });
  });
}

function expect(condition, message) {
  if (!condition) throw new Error(message);
}

function expectEqual(actual, expected, what) {
  expect(actual === expected, `${what}: expected ${JSON.stringify(expected)}, got ${JSON.stringify(actual)}`);
}

class Client {
  cookies = new Map();

  async request(path, { form } = {}) {
    const response = await fetch(new URL(path, URL_BASE), {
      method: form ? "POST" : "GET",
      body: form && new URLSearchParams(form),
      headers: { cookie: [...this.cookies].map(([name, value]) => `${name}=${value}`).join("; ") },
      redirect: "manual",
      signal: AbortSignal.timeout(60_000),
    });
    for (const line of response.headers.getSetCookie()) {
      const [, name, value] = /^([^=]+)=([^;]*)/.exec(line);
      this.cookies.set(name, value);
    }
    return { status: response.status, headers: response.headers, text: await response.text() };
  }

  async api(form) {
    const { status, text } = await this.request("/w/api.php", { form: { ...form, format: "json", formatversion: "2" } });
    expectEqual(status, 200, `api ${form.action}`);
    const data = JSON.parse(text);
    expect(!data.error, `api ${form.action}: ${JSON.stringify(data.error)}`);
    return data;
  }

  async edit(title, text) {
    const { query } = await this.api({ action: "query", meta: "tokens" });
    const { edit } = await this.api({ action: "edit", title, text, token: query.tokens.csrftoken });
    expectEqual(edit.result, "Success", `edit ${title}`);
    return edit;
  }

  async login() {
    const { query } = await this.api({ action: "query", meta: "tokens", type: "login" });
    const { clientlogin } = await this.api({
      action: "clientlogin", username: USERNAME, password: PASSWORD, logintoken: query.tokens.logintoken, loginreturnurl: `${URL_BASE}/`, rememberMe: "1",
    });
    expectEqual(clientlogin.status, "PASS", "login");
  }
}

// Chrome is the browser that GitHub's runners have.
async function browse(action) {
  const { chromium } = createRequire(new URL("runtime-test/", import.meta.url))("playwright-core");
  const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : { channel: "chrome" });
  try {
    const page = await browser.newPage({ baseURL: URL_BASE });
    page.setDefaultTimeout(20_000);
    // Answer the cookie consent dialog, which would cover the page.
    await page.context().addCookies([{ name: "consent", value: "analytics_storage=denied&ad_storage=denied&ad_user_data=denied&ad_personalization=denied", url: URL_BASE }]);
    await action(page);
  } finally {
    await browser.close();
  }
}

async function submitLogin(page, password, answer, username = USERNAME) {
  await page.locator("#wpName1").fill(username);
  await page.locator("#wpPassword1").fill(password);
  if (answer !== undefined) await page.locator("[name=captchaWord]").fill(answer);
  await page.locator("#wpPassword1").press("Enter");
}

async function rememberCookie(page) {
  const cookie = (await page.context().cookies()).find(({ name }) => name === "wikiToken");
  return cookie ? cookie.expires - Date.now() / 1000 : 0;
}

const isInfo = (url) => url.searchParams.get("action") === "info" && !url.searchParams.has("returnto") && decodeURIComponent(url.href).includes("Runtime_login");

async function solveCaptcha(page) {
  const text = await page.locator("form[name=userlogin]").textContent();
  const [, a, sign, b] = /(\d+)\s*([+−-])\s*(\d+)\s*=/.exec(text) ?? [];
  expect(sign, `no captcha in the form: ${text}`);
  return String(sign === "+" ? Number(a) + Number(b) : Number(a) - Number(b));
}

const forgetFailedLogins = () => docker("exec", REDIS, "sh", "-c", "redis-cli --scan --pattern '*:badlogin:*' | xargs -r redis-cli del");

const tests = {
  "extensions and patches": async () => {
    const client = new Client();
    const { query } = await client.api({ action: "query", meta: "siteinfo", siprop: "extensions" });
    const names = query.extensions.map(({ name }) => name);
    const expected = JSON.parse(readFileSync(resolve(FILES, "extensions.json"), "utf8"));
    const missing = expected.filter((name) => !names.includes(name));
    const extra = names.filter((name) => !expected.includes(name));
    expect(!missing.length && !extra.length, `extensions differ from hack/runtime-test/extensions.json: missing [${missing}], extra [${extra}]`);
    const { parse } = await client.api({
      action: "parse", contentmodel: "wikitext", text: '<syntaxhighlight lang="php" run="1" notebook="n">echo 1;</syntaxhighlight>',
    });
    for (const part of ["mw-highlight", 'run="1"', 'notebook="n"']) expect(parse.text.includes(part), `no ${part} in ${parse.text}`);
  },
  "login and session": async () => {
    const client = new Client();
    await client.login();
    expect(client.cookies.has("wiki_session"), `no wiki_session cookie: ${[...client.cookies.keys()]}`);
    const me = await client.request("/api/me");
    expectEqual(JSON.parse(me.text).me?.name, USERNAME, "/api/me");
    const session = client.cookies.get("wiki_session");
    await client.api({ action: "query", meta: "userinfo" });
    expectEqual(client.cookies.get("wiki_session"), session, "session cookie after another request");
  },
  "binder from a saved page": async () => {
    const client = new Client();
    await client.login();
    const edit = await client.edit("Binder:Runtime test", "* [[Runtime A]]\n* [[Runtime B]]");
    const { text } = await client.request("/api/binders");
    const binder = JSON.parse(text).find(({ id }) => id === edit.pageid);
    expectEqual(binder?.title, "Runtime_test", `binder ${edit.pageid} in ${text}`);
  },
  "edited page": async () => {
    const editor = new Client();
    await editor.login();
    const reader = new Client();
    for (const text of ["First version", "Second version"]) {
      await editor.edit("Runtime edit", text);
      const page = await reader.request("/wiki/Runtime_edit");
      expectEqual(page.status, 200, "page");
      expect(page.text.includes(text), `a reader does not see "${text}" after the edit`);
    }
  },
  "login page in a browser": () => browse(async (page) => {
    await page.route((url) => url.origin !== URL_BASE, (route) => route.fulfill({ status: 200, contentType: "text/html", body: "outside" }));
    // page.route() sees only the first request of a redirect chain, so the redirect to Google is stopped here.
    let target;
    await page.route("**/auth/redirect/google**", async (route) => {
      const response = await route.fetch({ maxRedirects: 0 });
      target = `${response.status()} ${response.headers().location}`;
      await route.fulfill({ status: 200, contentType: "text/html", body: "outside" });
    });
    await page.goto("/login?returnto=Runtime_login&returntoquery=action%3Dinfo");
    expectEqual(new URL(page.url()).searchParams.get("title"), "특수:로그인", "title after /login");
    const github = new URL(await page.getByRole("link", { name: "GitHub로 로그인" }).getAttribute("href"), URL_BASE);
    expectEqual(github.pathname, "/auth/redirect/github", "GitHub link");
    expectEqual(github.searchParams.get("returnto"), ":/w/index.php?title=Runtime_login&action=info", "return address of the GitHub link");
    await page.getByRole("link", { name: "Google로 로그인" }).click();
    await page.waitForURL("**/auth/redirect/google**");
    expect(target?.startsWith("302 https://accounts.google.com/"), `the Google button leads to ${target}`);
    await page.goto("/login?returnto=Runtime_login&returntoquery=action%3Dinfo");
    await submitLogin(page, PASSWORD);
    await page.waitForURL(isInfo);
    expect((await rememberCookie(page)) > 86400, "the login is not kept");
    await page.goto("/login?returnto=%3A%2Fforum&returntoquery=page%3D2");
    expectEqual(new URL(page.url()).pathname + new URL(page.url()).search, "/forum?page=2", "app page with a separate query");
    const me = await (await page.request.get("/api/me")).json();
    expectEqual(me.me?.name, USERNAME, "/api/me after the login form");
  }),
  "main navbar before and after scripts": () => browse(async (page) => {
    await page.route((url) => url.origin !== URL_BASE, (route) => route.abort());
    const layout = () => page.evaluate(() => {
      const navbar = document.querySelector("#navbar, #app-shell nav");
      const box = (element) => {
        const { x, y, width, height } = element.getBoundingClientRect();
        return [x, y, width, height].map(Math.round).join(" ");
      };
      const visible = (selector) => [...navbar.querySelectorAll(selector)].filter((element) => element.getBoundingClientRect().width);
      return {
        navbar: box(navbar),
        links: visible("a").map((link) => `${link.textContent.trim()} ${box(link)} ${getComputedStyle(link).color}`),
        icons: visible("svg").map(box),
        search: visible(".bg-background").map(box),
      };
    });
    const scripts = "**/_app/immutable/**/*.js";
    for (const width of [412, 1300]) {
      await page.setViewportSize({ width, height: 800 });
      for (const path of ["/", "/forum", "/tool/binder"]) {
        await page.route(scripts, (route) => route.abort());
        await page.goto(path);
        await page.locator("#app-shell").waitFor();
        const before = await layout();
        await page.unroute(scripts);
        await page.goto(path);
        await page.locator("#navbar").waitFor();
        expectEqual(await page.locator("#app-shell").count(), 0, `static navbars left on ${path}`);
        const after = await layout();
        for (const part of Object.keys(after)) expectEqual(JSON.stringify(before[part]), JSON.stringify(after[part]), `static ${part} on ${path} at ${width}px`);
      }
    }
  }),
  "article page with the skin": async () => {
    const client = new Client();
    const { query } = await client.api({ action: "query", list: "allpages", aplimit: "1" });
    const page = await client.request(`/wiki/${encodeURIComponent(query.allpages[0].title.replaceAll(" ", "_"))}`);
    expectEqual(page.status, 200, "article");
    const assets = [...page.text.matchAll(/\/w\/skins\/ZetaSkin\/dist\/app\.[^"]+\.(?:css|js)/g)].map(([path]) => path);
    for (const type of [".css", ".js"]) expect(assets.some((path) => path.endsWith(type)), `no skin ${type} in the page: ${assets}`);
    for (const path of new Set(assets)) expectEqual((await client.request(path)).status, 200, path);
  },
  "social login start": async () => {
    const client = new Client();
    const { status, headers } = await client.request("/auth/redirect/google");
    expectEqual(status, 302, "redirect");
    const target = new URL(headers.get("location"));
    expectEqual(target.origin + target.pathname, "https://accounts.google.com/o/oauth2/v2/auth", "authorization URL");
    expectEqual(target.searchParams.get("client_id"), "test-client", "client_id");
    expectEqual(target.searchParams.get("redirect_uri"), `${URL_BASE}/auth/callback/google`, "redirect_uri");
    const cookie = JSON.parse(Buffer.from(client.cookies.get("social_oauth") ?? "", "base64url").toString() || "{}");
    expectEqual(cookie.provider, "google", "provider in the cookie");
    expect(cookie.state && cookie.state === target.searchParams.get("state"), "state differs between the cookie and the URL");
  },
};

// Failed logins count per client address and per account, so these run one by one, in this order, after the others.
const lastTests = {
  "captcha for an account attacked from another address": async () => {
    await inApp(`
      for i in $(seq 21); do
        rm -f /tmp/jar
        token=$(curl -s -c /tmp/jar -b /tmp/jar 'http://127.0.0.1/w/api.php?action=query&meta=tokens&type=login&format=json' | php -r 'echo json_decode(stream_get_contents(STDIN))->query->tokens->logintoken;')
        curl -s -o /dev/null -c /tmp/jar -b /tmp/jar http://127.0.0.1/w/api.php --data-urlencode "logintoken=$token" \
          -d 'action=clientlogin&format=json&loginreturnurl=http://127.0.0.1/&username=${USERNAME}&password=wrong'
      done`);
    await browse(async (page) => {
      await page.goto("/login?returnto=Runtime_login&returntoquery=action%3Dinfo");
      expectEqual(await page.locator("[name=captchaWord]").count(), 0, "captchas before the login");
      await submitLogin(page, PASSWORD);
      await page.locator("[name=captchaWord]").waitFor();
      await submitLogin(page, PASSWORD, await solveCaptcha(page));
      await page.waitForURL(isInfo);
    });
  },
  "failed social login, then a password without keeping the login": () => browse(async (page) => {
    // A login that solved a captcha does not reset the count of the account.
    await forgetFailedLogins();
    await page.route("https://accounts.google.com/**", (route) => route.fulfill({ status: 200, contentType: "text/html", body: "outside" }));
    await page.goto(`/login?${new URLSearchParams({ returnto: "Runtime_login", returntoquery: "action=info&from=social" })}`);
    await page.getByRole("link", { name: "Google로 로그인" }).click();
    await page.waitForURL("https://accounts.google.com/**");
    const state = new URL(page.url()).searchParams.get("state");
    await page.goto(`/auth/callback/google?error=access_denied&state=${state}`);
    await page.getByText("소셜 인증에 실패했습니다.").waitFor();
    const remember = page.locator("#wpRemember");
    expect(await remember.isChecked(), "the login is not kept by default");
    await page.getByText("비밀번호 로그인에만 적용됩니다. Google·GitHub로 로그인하면 로그인 상태가 유지됩니다.").waitFor();
    await remember.uncheck();
    for (let i = 0; i < 3; i++) {
      expectEqual(await page.locator("[name=captchaWord]").count(), 0, `captchas after ${i} failed logins`);
      await Promise.all([page.waitForEvent("load"), submitLogin(page, "wrong")]);
      expect(!(await remember.isChecked()), `checked again after ${i + 1} failed logins`);
    }
    const question = await solveCaptcha(page);
    await Promise.all([page.waitForEvent("load"), submitLogin(page, PASSWORD, "wrong")]);
    expect(!(await remember.isChecked()), `checked again after the captcha ${question}`);
    await submitLogin(page, PASSWORD, await solveCaptcha(page));
    await page.waitForURL((url) => isInfo(url) && url.searchParams.get("from") === "social");
    expectEqual(await rememberCookie(page), 0, "lifetime of the login cookie");
    const me = await (await page.request.get("/api/me")).json();
    expectEqual(me.me?.name, USERNAME, "/api/me after the captcha");
  }),
  "social login is kept whatever the checkbox says": () => browse(async (page) => {
    const user = `(SELECT user_id FROM zetawiki.user WHERE user_name='${USERNAME}')`;
    await sql(`INSERT INTO zetawiki.user_social (provider, social_id, user_id) VALUES ('google', 12345, ${user});`);
    const [userId, socialId] = (await sql(`SELECT user_id, id FROM zetawiki.user_social WHERE social_id=12345;`)).trim().split("\n").at(-1).split("\t").map(Number);
    const bind = createHash("sha256").update("nonce").digest("hex");
    const payload = { user_id: userId, user_social_id: socialId, returnto: ":/w/index.php?title=Runtime_login&action=info", bind };
    await docker("exec", REDIS, "redis-cli", "set", "mwbridge:runtime", JSON.stringify(payload));
    await page.goto("/login");
    await page.locator("#wpRemember").uncheck();
    await page.context().addCookies([{ name: "social_bind", value: "nonce", url: URL_BASE }]);
    await page.goto("/w/rest.php/social/bridge?token=runtime");
    expect(isInfo(new URL(page.url())), `returned to ${page.url()}`);
    expect((await rememberCookie(page)) > 86400, "the social login is not kept");
    await page.goto("/w/index.php?title=Special:UserLogin&force=ChangeEmail");
    expectEqual(await page.locator(".zeta-reauth-social a").count(), 1, "reauthentication buttons");
    expectEqual(await page.locator(".zeta-login-social").count(), 0, "login buttons on the reauthentication form");
  }),
  "sixth login of an account in five minutes": async () => {
    const username = "RuntimeThrottle";
    await inApp(`su -s /bin/sh www-data -c 'php /app/w/maintenance/run.php createAndPromote ${username} ${PASSWORD}'`);
    await forgetFailedLogins();
    await browse(async (page) => {
      const error = page.locator("form[name=userlogin] .cdx-message--error");
      await page.goto("/login");
      for (let i = 1; i <= 5; i++) {
        const answer = i > 3 ? await solveCaptcha(page) : undefined;
        await Promise.all([page.waitForEvent("load"), submitLogin(page, "wrong", answer, username)]);
        const text = await error.textContent();
        expect(!text.includes("잠시 막혔습니다"), `blocked after ${i} logins: ${text}`);
      }
      await Promise.all([page.waitForEvent("load"), submitLogin(page, PASSWORD, await solveCaptcha(page), username)]);
      const text = await error.textContent();
      expect(text.includes("비밀번호가 맞아도 로그인되지 않습니다. 길어도 5분 뒤에는"), `message after the sixth login: ${text}`);
      const reset = new URL(await error.getByRole("link", { name: "비밀번호를 재설정" }).getAttribute("href"), URL_BASE);
      expectEqual((await page.request.get(reset.href)).status(), 200, "password reset page");
      const me = await (await page.request.get("/api/me")).json();
      expect(!me.me?.name, `logged in as ${me.me?.name}`);
    });
    for (const [uselang, part] of Object.entries({ ko: "길어도 5분 뒤에는", en: "wait up to 5 minutes", ja: "Too many login attempts" })) {
      const client = new Client();
      const { query } = await client.api({ action: "query", meta: "tokens", type: "login" });
      const { clientlogin } = await client.api({
        action: "clientlogin", username, password: PASSWORD, logintoken: query.tokens.logintoken, loginreturnurl: `${URL_BASE}/`, uselang,
      });
      expectEqual(clientlogin.messagecode, "login-throttled", `message code in ${uselang}`);
      expect(clientlogin.message.includes(part), `message in ${uselang}: ${clientlogin.message}`);
    }
  },
  "Turnstile on the login form only": async () => {
    await restartPhp({ TURNSTILE_SITE_KEY: "test-site-key", TURNSTILE_SECRET_KEY: "test-secret-key" });
    await forgetFailedLogins();
    const form = async (special) => {
      const { status, text } = await new Client().request(`/w/index.php?title=${encodeURIComponent(special)}`);
      expectEqual(status, 200, special);
      return { turnstile: text.includes('data-sitekey="test-site-key"'), arithmetic: text.includes('name="captchaWord"') };
    };
    const expectForm = async (special, turnstile, arithmetic, when) =>
      expectEqual(JSON.stringify(await form(special)), JSON.stringify({ turnstile, arithmetic }), `${special} ${when}`);
    await expectForm("특수:로그인", false, false, "before failed logins");
    for (let i = 0; i < 3; i++) {
      const client = new Client();
      const { query } = await client.api({ action: "query", meta: "tokens", type: "login" });
      const { clientlogin } = await client.api({
        action: "clientlogin", username: "RuntimeNobody", password: "wrong", logintoken: query.tokens.logintoken, loginreturnurl: `${URL_BASE}/`,
      });
      expectEqual(clientlogin.status, "FAIL", "login with a wrong password");
    }
    await expectForm("특수:로그인", true, false, "after three failed logins");
    await expectForm("특수:계정만들기", false, true, "with the keys");
    await restartPhp({ TURNSTILE_SITE_KEY: "", TURNSTILE_SECRET_KEY: "" });
    await expectForm("특수:로그인", false, true, "without the keys");
  },
};

function report() {
  if (!process.env.GITHUB_STEP_SUMMARY) return;
  const rows = times.map(({ kind, name, seconds, ok }) => `| ${kind} | ${name} | ${seconds} | ${ok ? "✅" : "❌"} |`);
  appendFileSync(process.env.GITHUB_STEP_SUMMARY, ["### Runtime test", "", "| | | seconds | |", "| --- | --- | ---: | --- |", ...rows, ""].join("\n"));
}

async function test(image) {
  try {
    await start(image);
    const results = await Promise.allSettled(Object.entries(tests).map(([name, action]) => timed("test", name, action)));
    for (const [name, action] of Object.entries(lastTests)) results.push(...(await Promise.allSettled([timed("test", name, action)])));
    const failed = results.filter(({ status }) => status === "rejected");
    for (const { reason } of failed) console.error(`\n${reason.stack}`);
    if (failed.length) throw new Error(`${failed.length} of ${results.length} tests failed`);
  } catch (error) {
    console.error(`\n❌ ${error.message}`);
    console.error(await run("docker", ["logs", "--tail", "60", APP], { check: false }));
    process.exitCode = 1;
  } finally {
    report();
  }
}

const [command, image] = process.argv.slice(2);
if (command === "up") await up();
else if (command === "test" && image) await test(image);
else if (command === "down") await down();
else {
  console.error("usage: node hack/runtime-test.mjs up | test <image> | down");
  process.exitCode = 2;
}
