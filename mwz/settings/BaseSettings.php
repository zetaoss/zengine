<?php

$wgSitename = '제타위키';
$wgServer   = getenv('APP_URL');

$wgArticlePath      = '/wiki/$1';
$wgScriptPath       = '/w';
$wgResourceBasePath = '/w';

$wgLanguageCode  = 'ko';
$wgLocaltimezone = 'Asia/Seoul';

// Keep the Korean core message overrides with site settings instead of patching MediaWiki's i18n file.
$wgHooks['MessagesPreLoad'][] = static function ( $title, &$message, $code ) {
    if ( $code !== 'ko' ) {
        return true;
    }

    static $messages = [
        'Skin-action-viewsource' => '소스',
        'Minoreditletter' => 'm',
        'Newpageletter' => 'N',
        'Boteditletter' => 'b',
    ];

    if ( array_key_exists( $title, $messages ) ) {
        $message = $messages[$title];
    }

    return true;
};

$wgSecretKey  = getenv('MW_SECRET_KEY');
$wgUpgradeKey = getenv('MW_UPGRADE_KEY');

$wgAuthenticationTokenVersion = '1';

$wgRightsUrl  = 'https://creativecommons.org/licenses/by-sa/4.0/';
$wgRightsText = '크리에이티브 커먼즈 저작자표시-동일조건변경허락';
$wgRightsIcon = '/w/resources/assets/licenses/cc-by-sa.png';

$wgEmergencyContact = 'admin@mail.zetawiki.com';
$wgPasswordSender   = 'no-reply@mail.zetawiki.com';

// ---- database ----
$wgDBtype     = 'mysql';
$wgDBserver   = getenv('DB_HOST') . ':3306';
$wgDBname     = 'zetawiki';
$wgDBuser     = getenv('DB_USERNAME');
$wgDBpassword = getenv('DB_PASSWORD');

$wgSharedTables[] = 'actor';

// ---- caches ----

$wgObjectCaches['redis-volatile'] = ['class' => 'RedisBagOStuff', 'servers' => [getenv('REDIS_VOLATILE_HOST') . ':6379']];
$wgObjectCaches['redis-persist']  = ['class' => 'RedisBagOStuff', 'servers' => [getenv('REDIS_PERSIST_HOST') . ':6379']];

$wgMainCacheType              = 'redis-volatile';
$wgMessageCacheType           = 'redis-volatile';
$wgUseLocalMessageCache       = true;
$wgLanguageConverterCacheType = 'redis-volatile';
$wgSessionCacheType           = 'redis-persist';

$wgParserCacheType       = CACHE_DB;
$wgParserCacheExpireTime = 86400 * 30;
$wgUseParsoidParser      = false;
$wgMemCachedServers      = [];

$wgCacheDirectory                 = "$IP/cache";
$wgLocalisationCacheConf['store'] = 'array';

$wgJobRunRate             = 0;

// ---- CDN ----
$wgUseCdn    = true;
$wgCdnMaxAge = 86400 * 3;
if (is_string($wgServer) && $wgServer !== '') {
    $wgInternalServer = preg_replace('/^https:/i', 'http:', $wgServer);
}
// libcurl CURLOPT_PROXY defaults to port 1080 when omitted, so ensure an explicit :80 on bare hosts.
$wgCdnServers = array_map(
    static fn (string $s): string => preg_match('/:\d+$/', $s) ? $s : "$s:80",
    array_filter(array_map('trim', explode(',', (string)getenv('MW_CDN_SERVERS'))))
);

// ---- uploads ----
$wgEnableUploads     = true;
$wgUseImageMagick    = true;
$wgUseInstantCommons = true;

$wgMaxUploadSize                = 8388608; # 8Mi
$wgAllowCopyUploads             = true;
$wgCopyUploadsFromSpecialUpload = true;

array_push($wgFileExtensions, 'pdf', 'ppt', 'jp2', 'doc', 'docx', 'xls', 'xlsx', 'zip', 'mp3', 'svg', 'diff');

// ---- Shellbox ----
$wgShellboxUrls      = ['score' => getenv('SHELLBOX_SCORE_URL')];
$wgShellboxSecretKey = getenv('SHELLBOX_SECRET_KEY');

// ---- users and permissions ----
$wgAccountCreationThrottle = [['count' => 1, 'seconds' => 86400]];

$wgCookiePrefix = 'wiki';
$wgRememberMe   = 'always';

$wgGroupPermissions['*']['edit']                      = false;
$wgGroupPermissions['user']['move']                   = false;
$wgGroupPermissions['autoconfirmed']['upload_by_url'] = true;
$wgGroupPermissions['autoconfirmed']['move']          = true;
$wgGroupPermissions['autoconfirmed']['movefile']      = true;
$wgGroupPermissions['autoconfirmed']['move-subpages'] = true;
$wgGroupPermissions['autoconfirmed']['move-rootuserpages'] = true;
$wgGroupInheritsPermissions['confirmed'] = 'autoconfirmed';
$wgGroupPermissions['eliminator']['delete']           = true;
$wgGroupPermissions['eliminator']['undelete']         = true;
$wgGroupPermissions['eliminator']['browsearchive']    = true;
$wgGroupPermissions['eliminator']['deletedhistory']   = true;
$wgGroupPermissions['eliminator']['deletedtext']      = true;

$wgDefaultUserOptions['usenewrc']       = 0;
$wgDefaultUserOptions['numberheadings'] = 1;
$wgDefaultUserOptions['usebetatoolbar'] = 1;

// ---- content ----
$wgFixDoubleRedirects = true;
$wgMaxArticleSize     = 512;

$wgEnableMagicLinks = ['ISBN' => true, 'PMID' => true, 'RFC' => true];

$wgFeed                  = false;
$wgShowArchiveThumbnails = false;
$wgAllowExternalImages   = true;
$wgExternalLinkTarget    = '_blank';

// ---- search engines and link previews ----
$wgEnableCanonicalServerLink = true;
$wgSkinMetaTags              = ['og:site_name', 'og:title'];
$wgSitemapApiConfig          = ['enabled' => true, 'skipRedirects' => true];
$wgSitemapNamespaces         = [NS_MAIN];

// ---- skin ----
$wgDefaultSkin = 'zetaskin';
wfLoadSkin('ZetaSkin');

define('AVATAR_BASE_URL', getenv('AVATAR_BASE_URL'));
define('GA_MEASUREMENT_ID', getenv('GA_MEASUREMENT_ID'));
define('AD_CLIENT', getenv('AD_CLIENT'));
define('AD_SLOTS', array_filter(explode(',', getenv('AD_SLOTS'))));
