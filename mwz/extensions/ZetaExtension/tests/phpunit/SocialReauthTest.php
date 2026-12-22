<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Auth\SocialReauth;

final class SocialReauthTest extends TestCase
{
    public static function cases(): array
    {
        $now = 1_000_000;

        return [
            'within integer limit' => [true, $now - 100, null, 3600, $now],
            'past integer limit' => [false, $now - 3601, null, 3600, $now],
            'at integer limit' => [true, $now - 3600, null, 3600, $now],
            'integer limit uses the auth time even after an action' => [false, $now - 4000, $now - 10, 3600, $now],
            'no limit' => [true, $now - 999_999, null, -1, $now],
            'pair: recent action extends the rolling window' => [true, $now - 500, $now - 50, [300, 3600], $now],
            'pair: no recent action, rolling window passed' => [false, $now - 500, null, [300, 3600], $now],
            'pair: hard auth limit passed despite recent action' => [false, $now - 4000, $now - 10, [300, 3600], $now],
            'pair: no hard limit' => [true, $now - 99_999, $now - 10, [300, -1], $now],
            'pair: no rolling limit' => [true, $now - 3000, null, [-1, 3600], $now],
            'future auth time counts as now' => [true, $now + 50, null, 10, $now],
        ];
    }

    #[DataProvider('cases')]
    public function testIsFresh(bool $expected, int $authAt, ?int $lastActionAt, int|array $threshold, int $now): void
    {
        $this->assertSame($expected, SocialReauth::isFresh($authAt, $lastActionAt, $threshold, $now));
    }
}
