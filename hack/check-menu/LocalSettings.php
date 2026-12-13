<?php

require "$IP/BaseSettings.php";

$wgServer = 'http://localhost';
$wgSecretKey = 'check-menu';

$wgDBtype = 'sqlite';
$wgDBname = 'menu';
$wgDBserver = '';
$wgSQLiteDataDir = '/tmp/check-menu';

$wgMainCacheType = CACHE_NONE;
$wgMessageCacheType = CACHE_NONE;
$wgLanguageConverterCacheType = CACHE_NONE;
$wgSessionCacheType = CACHE_DB;
$wgParserCacheType = CACHE_NONE;
$wgCacheDirectory = false;
$wgJobTypeConf['default'] = ['class' => 'JobQueueDB'];
$wgUseCdn = false;
$wgUseInstantCommons = false;
