# MediaWiki Patches

`mwz/patches/*.patch` contains diffs that modify MediaWiki core and extensions. The image `base` stage applies them to the MediaWiki directory with `patch -p1 --fuzz=0`, in filename order. A patch that does not apply causes the build to fail. Patches include only changed lines, rather than whole files, so upgrading MediaWiki or an extension does not silently overwrite upstream changes.

| Patch | Target | Description |
| --- | --- | --- |
| `ready-tooltip-accesskeys.patch` | `resources/src/mediawiki.page.ready/ready.js` | Omits access-key hints from tooltips. |
| `skin-defaults-css-vars.patch` | `resources/src/mediawiki.less/mediawiki.skin.defaults.less` | Replaces color values with CSS variables (`var(--…)`). `svelte/src/shared/assets/appcolor-mw.css` defines the values for light and dark themes. |
| `SyntaxHighlight-attributes.patch` | `extensions/SyntaxHighlight_GeSHi/includes/SyntaxHighlight.php` | Allows attributes such as `run`, `fold`, and `notebook` on `<syntaxhighlight>` for code execution and related features. |

Korean core message overrides are registered with MediaWiki's `MessagesPreLoad` hook in `mwz/settings/BaseSettings.php`.

The image also unpacks and compiles the Pygments bundled with SyntaxHighlight (`Dockerfile`, `prod` stage), because it starts once per code block. `pygments/pygmentize` stays the program that the extension runs, so `$wgPygmentizePath` is not set.

## Updating a patch

Extract the original file from the MediaWiki image (`mediawiki:<version>-fpm`) or the installed extension. Put it under `a/<path>` and `b/<path>`, edit the copy under `b`, then create the diff:

```sh
diff -u --label a/<path> --label b/<path> a/<path> b/<path> > mwz/patches/<name>.patch
```

If a patch no longer applies after upgrading MediaWiki or an extension, recreate the same change against the new upstream file.
