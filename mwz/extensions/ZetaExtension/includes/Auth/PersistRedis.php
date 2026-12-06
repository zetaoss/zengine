<?php

namespace ZetaExtension\Auth;

use Redis;
use RuntimeException;

final class PersistRedis
{
    private const PORT = 6379;

    private const TIMEOUT_SECONDS = 2.0;

    private static ?Redis $redis = null;

    public static function connect(): Redis
    {
        if (self::$redis !== null) {
            return self::$redis;
        }

        $host = getenv('REDIS_PERSIST_HOST');
        if (! is_string($host) || $host === '') {
            throw new RuntimeException('REDIS_PERSIST_HOST is not set');
        }

        $redis = new Redis;
        if (! $redis->connect($host, self::PORT, self::TIMEOUT_SECONDS)) {
            throw new RuntimeException("cannot connect to persist Redis at {$host}");
        }
        $redis->setOption(Redis::OPT_READ_TIMEOUT, self::TIMEOUT_SECONDS);

        return self::$redis = $redis;
    }
}
