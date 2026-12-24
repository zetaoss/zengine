<?php

namespace ZetaExtension\Auth;

class ReturnTo
{
    public static function route(string $returnto): ?string
    {
        if (! str_starts_with($returnto, ':/')) {
            return null;
        }
        $route = preg_replace_callback('/[^\x21-\x7E]+|\\\\/', static fn ($m) => rawurlencode($m[0]), substr($returnto, 1));

        return str_starts_with($route, '//') ? null : $route;
    }
}
