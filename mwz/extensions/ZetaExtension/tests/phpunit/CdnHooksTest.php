<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Cdn\CdnHooks;

final class CdnHooksTest extends TestCase
{
    public static function cases(): array
    {
        return [
            'anonymous view' => [true, 'GET', false],
            'anonymous head' => [true, 'HEAD', false],
            'anonymous post' => [false, 'POST', false],
            'logged-in view' => [false, 'GET', true],
            'logged-in post' => [false, 'POST', true],
        ];
    }

    #[DataProvider('cases')]
    public function testIsAnonymousRead(bool $expected, string $method, bool $registered): void
    {
        self::assertSame($expected, CdnHooks::isAnonymousRead($method, $registered));
    }
}
