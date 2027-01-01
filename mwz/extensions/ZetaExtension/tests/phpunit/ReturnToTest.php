<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Auth\ReturnTo;

class ReturnToTest extends TestCase
{
    public static function routes(): array
    {
        return [
            'app page' => ['/forum?page=2&q=a#x', ':/forum?page=2&q=a#x'],
            'root' => ['/', ':/'],
            'Korean' => ['/wiki/%EB%8C%80%EB%AC%B8', ':/wiki/대문'],
            'wiki title' => [null, '대문'],
            'empty' => [null, ''],
            'other host' => [null, '://evil.example'],
            'full URL' => [null, 'https://evil.example'],
            'backslash' => ['/%5Cevil.example', ':/\\evil.example'],
            'two backslashes' => [null, ':\\\\evil.example'],
            'tab' => ['/%09/evil.example', ":/\t/evil.example"],
            'newline' => ['/%0D%0A/evil.example', ":/\r\n/evil.example"],
        ];
    }

    #[DataProvider('routes')]
    public function testRoute(?string $expected, string $returnto): void
    {
        $this->assertSame($expected, ReturnTo::route($returnto));
    }

    public function testQuery(): void
    {
        $this->assertSame('/forum?page=2', ReturnTo::route(':/forum', 'page=2'));
        $this->assertSame('/forum?q=a&page=2#x', ReturnTo::route(':/forum?q=a#x', 'page=2'));
        $this->assertSame(':/forum?page=2', ReturnTo::socialRoute(':/forum', 'page=2'));
        $this->assertSame('', ReturnTo::socialRoute('://evil.example', 'page=2'));
        $this->assertNull(ReturnTo::route('://evil.example', 'page=2'));
    }
}
