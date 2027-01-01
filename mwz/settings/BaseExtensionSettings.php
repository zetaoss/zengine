<?php

// bundled
wfLoadExtension('CategoryTree');
wfLoadExtension('Cite');
wfLoadExtension('CiteThisPage');
wfLoadExtension('CodeEditor');
wfLoadExtension('ConfirmEdit');
wfLoadExtension('DiscussionTools');
wfLoadExtension('Echo');
wfLoadExtension('Gadgets');
wfLoadExtension('ImageMap');
wfLoadExtension('InputBox');
wfLoadExtension('Linter');
wfLoadExtension('LoginNotify');
wfLoadExtension('MultimediaViewer');
wfLoadExtension('Nuke');
wfLoadExtension('OATHAuth');
wfLoadExtension('PageImages');
wfLoadExtension('ParserFunctions');
wfLoadExtension('PdfHandler');
wfLoadExtension('Poem');
wfLoadExtension('ReplaceText');
wfLoadExtension('Scribunto');
wfLoadExtension('SecureLinkFixer');
wfLoadExtension('SpamBlacklist');
wfLoadExtension('SyntaxHighlight_GeSHi');
wfLoadExtension('TemplateData');
wfLoadExtension('TextExtracts');
wfLoadExtension('Thanks');
wfLoadExtension('TitleBlacklist');
wfLoadExtension('VisualEditor');
wfLoadExtension('WikiEditor');

// extra
wfLoadExtension('CharInsert');
wfLoadExtension('CrawlerProtection');
wfLoadExtension('EmbedVideo');
wfLoadExtension('MsUpload');
wfLoadExtension('OAuth');
wfLoadExtension('QuickInstantCommons');
wfLoadExtension('SimpleMaps');
wfLoadExtension('SimpleMarkdown');
wfLoadExtension('SimpleMathJax');
wfLoadExtension('SimpleMermaid');
wfLoadExtension('TemplateStyles');
wfLoadExtension('ZetaExtension');

$wgEmbedVideoRequireConsent = false;
$wgEmbedVideoUseEmbedStyleForLocalVideos = false;

$wgOAuth2PrivateKey = '/run/secrets/oauth2/private.key';
$wgOAuth2PublicKey = '/run/secrets/oauth2/public.key';
$wgMWOAuthSharedUserIDs = true;
$wgMWOAuthSharedUserSource = 'local';
$wgGroupPermissions['user']['mwoauthproposeconsumer'] = true;
$wgGroupPermissions['user']['mwoauthupdateownconsumer'] = true;
$wgGroupPermissions['sysop']['mwoauthmanageconsumer'] = true;

$wgVisualEditorUseSingleEditTab            = true;
$wgDefaultUserOptions['visualeditor-tabs'] = 'prefer-wt';
$wgHiddenPrefs[]                           = 'visualeditor-tabs';

$wgScribuntoDefaultEngine = 'luasandbox';

if (getenv('TURNSTILE_SITE_KEY') && getenv('TURNSTILE_SECRET_KEY')) {
    wfLoadExtension('ConfirmEdit/Turnstile');
    $wgTurnstileSiteKey                = getenv('TURNSTILE_SITE_KEY');
    $wgTurnstileSecretKey              = getenv('TURNSTILE_SECRET_KEY');
    $wgCaptchaTriggers['badlogin']     = ['trigger' => true, 'class' => 'Turnstile'];
    $wgCaptchaTriggers['loginattempt'] = ['trigger' => false, 'class' => 'Turnstile'];
}
