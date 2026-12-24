<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\TestCase;
use ZetaExtension\Auth\SocialPending;

final class SocialPendingTest extends TestCase
{
    public function test_only_the_stored_value_matches(): void
    {
        $this->assertTrue(SocialPending::matches('abc', 'abc'));
        foreach ([[false, 'abc'], [false, ''], ['', ''], ['abc', 'abd'], ['abc', ''], ['abc', null]] as [$stored, $pending]) {
            $this->assertFalse(SocialPending::matches($stored, $pending), json_encode([$stored, $pending]));
        }
    }

    public function test_key_matches_the_go_server(): void
    {
        $this->assertSame('socialpending:facebook:123', SocialPending::key('facebook', '123'));
    }
}
