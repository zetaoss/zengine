<?php
// Validate the files used by the HTTP server and MediaWiki in a built image.
function readManifest(string $file): array {
    return json_decode(file_get_contents($file), true, 512, JSON_THROW_ON_ERROR);
}

$dist = '/app/svelte/dist';
$skin = '/app/w/skins/ZetaSkin';
$release = readManifest("$dist/version.json");
$version = ltrim($release['gitVersion'], 'v');
foreach (["$skin/skin.json", '/app/w/extensions/ZetaExtension/extension.json'] as $file) {
    if (readManifest($file)['version'] !== $version) {
        throw new RuntimeException("Version mismatch in $file");
    }
}

$assets = require "$skin/dist/assets.php";
foreach (['js', 'css'] as $key) {
    $file = "$skin/dist/" . $assets[$key];
    if (!is_file($file) || !filesize($file)) {
        throw new RuntimeException("Missing asset $file");
    }
}

$hash = substr(hash_file('sha256', "$dist/track.js"), 0, 8);
if ($assets['track'] !== $hash || !str_contains(file_get_contents("$dist/index.html"), "/track.js?v=$hash")) {
    throw new RuntimeException('Tracking script hash mismatch');
}
