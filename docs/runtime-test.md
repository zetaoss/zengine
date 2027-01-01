# Runtime test

The `docker-build` job of a pull request starts the image it built and tests it (`hack/runtime-test.mjs`). `make runtime-test` does the same locally.

It covers what this repository adds to MediaWiki, not MediaWiki itself:

| Test | Checks |
| --- | --- |
| extensions and patches | The loaded extensions are exactly those in `hack/runtime-test/extensions.json` (update it when `BaseExtensionSettings.php` changes), and the SyntaxHighlight patch keeps our extra attributes |
| login and session | `clientlogin`, as the login page calls it, gives a session that `/api/me` recognizes; the cookie name and session store come from `BaseSettings.php` |
| binder from a saved page | Saving a binder page runs the ZetaExtension hook, and `/api/binders` lists it |
| edited page | A reader sees each edit at once |
| login page in a browser | `/login` leads to MediaWiki's form with the return address, the form signs in and keeps the login, and the Google button leaves for Google (answered by the test). Uses Chrome; set `CHROME=<path>` if it is not installed as `google-chrome` |
| main navbar before and after scripts | On the main app, at mobile and desktop widths, the static navbar in `app.html` has the same size, links, icons and search box as the real one that replaces it |
| article page with the skin | An article renders with ZetaSkin, and its built CSS and JS are served |
| social login start | `/auth/redirect/google` sends the browser to Google's authorization URL with the same state as in the cookie; Google is not contacted |
| captcha for an account attacked from another address | After 21 failed logins from inside the container, the first login with the right password from another address asks for the captcha, and solving it returns to the page with its query |
| failed social login, then a password without keeping the login | The form shows the social error; "keep me logged in" stays unchecked after wrong passwords and a wrong captcha; the login returns to the page with its query and leaves no lasting cookie |
| social login is kept whatever the checkbox says | The bridge sets a lasting cookie, and the reauthentication form shows only its own buttons |
| sixth login of an account in five minutes | After five wrong passwords, the right one is refused with our message, which links to the password reset page; the message is in Korean, in English, and in English for other languages |
| Turnstile on the login form only | With the Turnstile keys set, the login form shows the widget after three failed logins and the signup form keeps the arithmetic captcha; without the keys the login form returns to it. Cloudflare is not contacted |

## How it runs

- `up` starts MariaDB and Redis. The job runs it in the background before the image build, so they are ready when the build ends.
- `test <image>` installs MediaWiki into the empty database, loads `goapp/app/database/schema.sql`, applies the Go migrations, runs `update.php`, starts PHP-FPM, the Go server and nginx in one container, and runs the tests at the same time. Each test creates its own data, so they do not depend on each other. The last five run one by one after the rest, because MediaWiki counts failed logins per client address and per account.
- `down` removes the containers. `make runtime-test` also does this when a test fails; `KEEP=1` leaves them for a look.

The container names and the port (18080) are fixed, and `up` removes the containers of an earlier run, so run it once at a time on one computer.

The test stays in the build job because moving the image (about 2 GB) to another job takes longer than the test.

The job summary lists the seconds each step took. For the trend, compare runs of the workflow; a slow run does not fail, but the step has a time limit.

## Database schema

`goapp/app/database/schema.sql` has the structure of the tables that existed before the Go migrations, for an empty database only. It also records the migrations it already contains, so `tool migrate` applies only the later ones. Put every schema change in a new migration, not in this file.
