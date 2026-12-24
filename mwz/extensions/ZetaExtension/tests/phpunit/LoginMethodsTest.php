<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Auth\LoginMethods;

final class LoginMethodsTest extends TestCase
{
    private const ENABLED = ['google', 'github', 'facebook'];

    private static function social(int $id, string $provider, ?string $deauthorizedAt = null): array
    {
        $reason = LoginMethods::unusableReason($provider, $deauthorizedAt, self::ENABLED);

        return ['id' => $id, 'provider' => $provider, 'usable' => $reason === null, 'reason' => $reason];
    }

    public static function passwordRemoveCases(): array
    {
        return [
            'password and no social' => ['last_method', true, []],
            'password and one social' => [null, true, [self::social(1, 'google')]],
            'password and only a deauthorized social' => ['last_method', true, [self::social(1, 'facebook', '20261222000000')]],
            'password and only a disabled provider' => ['last_method', true, [self::social(1, 'myspace')]],
            'password and only a provider without credentials' => ['last_method', true, [['id' => 1, 'provider' => 'google', 'usable' => LoginMethods::unusableReason('google', null, ['github']) === null]]],
            'password, deauthorized and usable socials' => [null, true, [self::social(1, 'facebook', '20261222000000'), self::social(2, 'github')]],
            'no password' => ['no_password', false, [self::social(1, 'google')]],
        ];
    }

    #[DataProvider('passwordRemoveCases')]
    public function testPasswordRemove(?string $expected, bool $hasPassword, array $socials): void
    {
        $this->assertSame($expected, LoginMethods::passwordRemoveError($hasPassword, $socials));
    }

    public static function unlinkCases(): array
    {
        return [
            'no password, one social' => ['last_method', false, [self::social(1, 'google')], 1],
            'no password, two socials' => [null, false, [self::social(1, 'google'), self::social(2, 'github')], 1],
            'password and one social' => [null, true, [self::social(1, 'google')], 1],
            'no password, other social deauthorized' => ['last_method', false, [self::social(1, 'google'), self::social(2, 'facebook', '20261222000000')], 1],
            'no password, other social on a disabled provider' => ['last_method', false, [self::social(1, 'google'), self::social(2, 'myspace')], 1],
            'unlinking an unusable social keeps the usable one' => [null, false, [self::social(1, 'google'), self::social(2, 'facebook', '20261222000000')], 2],
            'not linked to this user' => ['not_found', true, [self::social(1, 'google')], 9],
        ];
    }

    #[DataProvider('unlinkCases')]
    public function testUnlink(?string $expected, bool $hasPassword, array $socials, int $id): void
    {
        $this->assertSame($expected, LoginMethods::unlinkError($hasPassword, $socials, $id));
    }

    public function testUnusableReason(): void
    {
        $this->assertNull(LoginMethods::unusableReason('google', null, self::ENABLED));
        $this->assertSame('deauthorized', LoginMethods::unusableReason('facebook', '20261222000000', self::ENABLED));
        $this->assertSame('disabled', LoginMethods::unusableReason('myspace', null, self::ENABLED));
        $this->assertSame('disabled', LoginMethods::unusableReason('google', null, ['github']));
    }

    public function testLinkOwnershipAndProviderConstraints(): void
    {
        $google = [self::social(1, 'google')];
        $this->assertNull(LoginMethods::linkError(null, 10, 'google', []));
        $this->assertNull(LoginMethods::linkError(10, 10, 'google', $google));
        $this->assertSame('linked_elsewhere', LoginMethods::linkError(20, 10, 'google', []));
        $this->assertSame('provider_already_linked', LoginMethods::linkError(null, 10, 'google', $google));
        $this->assertNull(LoginMethods::linkError(null, 10, 'github', $google));
    }

    public function testEnabledProvidersNeedBothCredentials(): void
    {
        $saved = [];
        foreach (['GOOGLE', 'GITHUB', 'FACEBOOK'] as $p) {
            foreach (['_CLIENT_ID', '_CLIENT_SECRET'] as $k) {
                $saved[$p.$k] = getenv($p.$k);
                putenv($p.$k);
            }
        }
        putenv('GOOGLE_CLIENT_ID=id');
        putenv('GOOGLE_CLIENT_SECRET=secret');
        putenv('GITHUB_CLIENT_ID=id');
        putenv('FACEBOOK_CLIENT_SECRET=secret');
        try {
            $this->assertSame(['google'], LoginMethods::enabledProviders());
        } finally {
            foreach ($saved as $k => $v) {
                putenv($v === false ? $k : $k.'='.$v);
            }
        }
    }

    public function testHasPasswordHash(): void
    {
        $this->assertTrue(LoginMethods::hasPasswordHash(':pbkdf2:sha512:30000:64:abc:def'));
        $this->assertFalse(LoginMethods::hasPasswordHash(''));
        $this->assertFalse(LoginMethods::hasPasswordHash(null));
        $this->assertFalse(LoginMethods::hasPasswordHash(':null:'));
    }

    public function testIsLinkable(): void
    {
        $row = static fn (string $provider, ?string $deletedAt = null, ?string $deauthorizedAt = null): object => (object) [
            'provider' => $provider, 'deleted_at' => $deletedAt, 'deauthorized_at' => $deauthorizedAt,
        ];

        $this->assertTrue(LoginMethods::isLinkable($row('github'), 'github'));
        $this->assertTrue(LoginMethods::isLinkable($row('GitHub'), 'github'));
        $this->assertFalse(LoginMethods::isLinkable($row('Google'), 'github'));
        $this->assertFalse(LoginMethods::isLinkable($row('GitHub', '2026-01-01 00:00:00'), 'github'));
        $this->assertFalse(LoginMethods::isLinkable($row('GitHub', null, '2026-01-01 00:00:00'), 'github'));
    }

    public function test_social_id_must_be_a_positive_decimal(): void
    {
        foreach (['1', '109876543210987654321', str_repeat('9', 25)] as $valid) {
            $this->assertTrue(LoginMethods::isSocialId($valid), $valid);
        }
        foreach (['', '0', '-1', '1.5', '1e3', ' 1', "1\n", 'abc', str_repeat('9', 26)] as $invalid) {
            $this->assertFalse(LoginMethods::isSocialId($invalid), json_encode($invalid));
        }
    }
}
