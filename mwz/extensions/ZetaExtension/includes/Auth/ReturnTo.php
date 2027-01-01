<?php

namespace ZetaExtension\Auth;

use MediaWiki\Title\Title;

class ReturnTo
{
    public static function socialRoute(string $returnto, string $query): string
    {
        if (str_starts_with($returnto, ':/')) {
            return str_starts_with($returnto, '://') ? '' : self::withQuery($returnto, $query);
        }
        $title = $returnto === '' ? null : Title::newFromText($returnto);

        return $title && ! $title->isExternal() ? ':'.$title->getLocalURL($query) : '';
    }

    public static function route(string $returnto, string $query = ''): ?string
    {
        if (! str_starts_with($returnto, ':/')) {
            return null;
        }
        $route = preg_replace_callback('/[^\x21-\x7E]+|\\\\/', static fn ($m) => rawurlencode($m[0]), substr(self::withQuery($returnto, $query), 1));

        return str_starts_with($route, '//') ? null : $route;
    }

    private static function withQuery(string $path, string $query): string
    {
        if ($query === '') {
            return $path;
        }
        [$base, $fragment] = explode('#', $path, 2) + [1 => null];

        return $base.(str_contains($base, '?') ? '&' : '?').$query.($fragment === null ? '' : '#'.$fragment);
    }
}
