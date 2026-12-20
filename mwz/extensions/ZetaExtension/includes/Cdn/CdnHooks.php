<?php

namespace ZetaExtension\Cdn;

use MediaWiki\MediaWikiServices;

final class CdnHooks
{
    public static function onBeforeInitialize($title, $unused, $output, $user, $request, $entryPoint): void
    {
        if (self::isAnonymousRead($request->getMethod(), $user->isRegistered())) {
            MediaWikiServices::getInstance()->getDBLoadBalancerFactory()->disableChronologyProtection();
        }
    }

    public static function isAnonymousRead(string $method, bool $registered): bool
    {
        return ! $registered && ($method === 'GET' || $method === 'HEAD');
    }
}
