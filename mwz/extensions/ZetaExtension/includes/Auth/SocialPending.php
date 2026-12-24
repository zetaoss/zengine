<?php

namespace ZetaExtension\Auth;

final class SocialPending
{
    public static function key(string $provider, string $socialId): string
    {
        return "socialpending:{$provider}:{$socialId}";
    }

    public static function matches(mixed $stored, mixed $pending): bool
    {
        return is_string($stored) && $stored !== '' && is_string($pending) && hash_equals($stored, $pending);
    }

    public static function isCurrent(string $provider, string $socialId, string $pending): bool
    {
        return self::matches(PersistRedis::connect()->get(self::key($provider, $socialId)), $pending);
    }

    public static function extend(string $provider, string $socialId, int $ttlSeconds): void
    {
        PersistRedis::connect()->expire(self::key($provider, $socialId), $ttlSeconds);
    }
}
