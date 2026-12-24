<?php

namespace ZetaExtension\Auth;

use MediaWiki\Rest\RequestInterface;
use MediaWiki\Rest\Response;

final class SocialBind
{
    public const LOGIN = 'social_bind';

    public const LINK = 'social_link_bind';

    public static function matches(RequestInterface $request, array $payload, string $cookie = self::LOGIN): bool
    {
        $nonce = $request->getCookieParams()[$cookie] ?? '';
        $bind = $payload['bind'] ?? '';
        if (! is_string($nonce) || $nonce === '' || ! is_string($bind) || $bind === '') {
            return false;
        }

        return hash_equals($bind, hash('sha256', $nonce));
    }

    public static function clear(Response $response, string $cookie = self::LOGIN): void
    {
        $response->setCookie($cookie, '', 1, [
            'prefix' => '',
            'path' => '/',
            'httpOnly' => true,
            'sameSite' => 'Lax',
        ]);
    }
}
