# Login and reauthentication

## Login pages

- `/login` (Svelte) offers social login (Google, GitHub) and username/password login (MediaWiki `clientlogin` API).
- ZetaExtension (`includes/Auth/Hooks.php`) sends MediaWiki's `Special:UserLogin` and `Special:UserLogout` to `/login` and `/logout`, keeping `returnto` and `returntoquery`.
- Social login: `/auth/redirect/{provider}` → provider → `/auth/callback/{provider}` (goapp) → a one-time `mwbridge:` token in persist Redis → `/w/rest.php/social/bridge` (ZetaExtension `RestSocialBridge`) sets the MediaWiki session and redirects to `returnto`.

## Reauthentication (security-sensitive operations)

MediaWiki asks a logged-in user to sign in again before security-sensitive operations such as `Special:BotPasswords` (`$wgReauthenticateTime`, default one hour). It redirects to `Special:UserLogin` with `force=<operation>`.

- Accounts with a local password stay on MediaWiki's native login page, which records the reauthentication itself.
- Accounts without a password (social login only) and anonymous users go to `/login?force=<operation>`. The page asks to sign in again and passes `force` to the social login, which carries it in the OAuth cookie and the bridge token.
- When the bridge gets `force`, it stores the user, operation and time in the session (`ZetaExtension:socialReauth`, `includes/Auth/SocialReauth.php`). The `SecuritySensitiveOperationStatus` hook turns MediaWiki's "reauthenticate" into "OK" for that user and operation within `$wgReauthenticateTime`. MediaWiki core and its own session keys are not touched.
- `force` must match `^[A-Za-z0-9_-]{1,64}$`; anything else is dropped and the login is an ordinary one.
- Varnish keeps `force=` requests away from its `Special:UserLogin` → `/login` rewrite, so ZetaExtension decides where they go.
