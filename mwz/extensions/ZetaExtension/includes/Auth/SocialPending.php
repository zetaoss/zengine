<?php

namespace ZetaExtension\Auth;

use MediaWiki\Rest\RequestInterface;
use MediaWiki\Rest\Response;

final class SocialPending
{
    public const TTL = 600;

    private const COOKIE = 'social_pending';

    private const CONFIRM_LUA = <<<'LUA'
local raw = redis.call('GET', KEYS[1])
if not raw then return {'pending_expired', ''} end
local record = cjson.decode(raw)
local user_id = tonumber(ARGV[1])
if record.user_id ~= 0 and record.user_id ~= user_id then
  redis.call('DEL', KEYS[1])
  return {'pending_user_mismatch', ''}
end
record.user_id = user_id
record.confirm_id = ARGV[2]
raw = cjson.encode(record)
redis.call('SET', KEYS[1], raw, 'KEEPTTL')
return {'ok', raw}
LUA;

    private const CONSUME_LUA = <<<'LUA'
local raw = redis.call('GET', KEYS[1])
if not raw then return {'pending_expired', ''} end
local record = cjson.decode(raw)
if record.user_id == 0 then return {'stale_confirmation', ''} end
if record.user_id ~= tonumber(ARGV[1]) then
  redis.call('DEL', KEYS[1])
  return {'pending_user_mismatch', ''}
end
if record.confirm_id ~= ARGV[2] then return {'stale_confirmation', ''} end
redis.call('DEL', KEYS[1])
return {'ok', raw}
LUA;

    public static function create(Response $response, array $join): void
    {
        $nonce = bin2hex(random_bytes(32));
        PersistRedis::connect()->setex(self::key($nonce), self::TTL, json_encode([
            'user_social_id' => (int) ($join['user_social_id'] ?? 0),
            'provider' => (string) ($join['provider'] ?? ''),
            'display_label' => (string) ($join['display_label'] ?? ''),
            'user_id' => 0,
            'confirm_id' => '',
        ], JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR));
        self::setCookie($response, $nonce, null);
    }

    public static function confirm(RequestInterface $request, int $userId): array
    {
        return self::run(self::CONFIRM_LUA, $request, $userId, bin2hex(random_bytes(16)));
    }

    public static function consume(RequestInterface $request, int $userId, string $confirmId): array
    {
        return self::run(self::CONSUME_LUA, $request, $userId, $confirmId);
    }

    public static function clear(Response $response): void
    {
        self::setCookie($response, '', 1);
    }

    private static function run(string $script, RequestInterface $request, int $userId, string $confirmId): array
    {
        $nonce = $request->getCookieParams()[self::COOKIE] ?? '';
        if (! is_string($nonce) || ! preg_match('/^[a-f0-9]{64}$/D', $nonce)) {
            return ['error' => 'pending_expired'];
        }
        $reply = PersistRedis::connect()->eval($script, [self::key($nonce), (string) $userId, $confirmId], 1);
        if (! is_array($reply)) {
            throw new \RuntimeException('pending social link script failed');
        }
        if ($reply[0] !== 'ok') {
            return ['error' => $reply[0]];
        }

        return ['record' => json_decode($reply[1], true, 512, JSON_THROW_ON_ERROR)];
    }

    private static function key(string $nonce): string
    {
        return 'socialpending:'.hash('sha256', $nonce);
    }

    private static function setCookie(Response $response, string $value, ?int $expire): void
    {
        $response->setCookie(self::COOKIE, $value, $expire, [
            'prefix' => '',
            'path' => '/',
            'httpOnly' => true,
            'sameSite' => 'Lax',
        ]);
    }
}
