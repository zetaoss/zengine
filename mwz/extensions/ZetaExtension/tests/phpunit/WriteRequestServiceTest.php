<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\WriteRequest\WriteRequestService;

class WriteRequestServiceTest extends TestCase
{
    private string $timeZone;

    protected function setUp(): void
    {
        $this->timeZone = date_default_timezone_get();
        date_default_timezone_set('Asia/Seoul');
    }

    protected function tearDown(): void
    {
        date_default_timezone_set($this->timeZone);
    }

    public static function times(): array
    {
        return [
            'just after midnight in Seoul' => ['2026-12-31 15:00:30', '2027-01-01T00:00:30+09:00'],
            'after 15:00 in Seoul' => ['2027-01-01 06:30:00', '2027-01-01T15:30:00+09:00'],
        ];
    }

    #[DataProvider('times')]
    public function testUtcDateTime(string $expected, string $time): void
    {
        $this->assertSame($expected, WriteRequestService::utcDateTime(strtotime($time)));
    }
}
