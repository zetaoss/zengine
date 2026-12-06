<?php

namespace ZetaExtension\Auth;

use MediaWiki\Rest\RequestInterface;
use MediaWiki\Rest\Response;

final class SocialBind
{
    private const COOKIE = 'social_bind';

    public static function matches(RequestInterface $request, array $payload): bool
    {
        $nonce = $request->getCookieParams()[self::COOKIE] ?? '';
        $bind = $payload['bind'] ?? '';
        if (! is_string($nonce) || $nonce === '' || ! is_string($bind) || $bind === '') {
            return false;
        }

        return hash_equals($bind, hash('sha256', $nonce));
    }

    public static function clear(Response $response): void
    {
        $response->setCookie(self::COOKIE, '', 1, [
            'prefix' => '',
            'path' => '/',
            'httpOnly' => true,
            'sameSite' => 'Lax',
        ]);
    }
}
