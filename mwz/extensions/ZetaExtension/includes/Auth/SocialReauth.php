<?php

namespace ZetaExtension\Auth;

use MediaWiki\Auth\AuthManager;
use MediaWiki\MainConfigNames;
use MediaWiki\MediaWikiServices;
use MediaWiki\Password\InvalidPassword;
use MediaWiki\Session\Session;
use MediaWiki\User\UserIdentity;

class SocialReauth
{
    private const KEY = 'ZetaExtension:socialReauth';

    public static function normalizeOperation(string $operation): string
    {
        return preg_match('/^[A-Za-z0-9_-]{1,64}$/', $operation) ? $operation : '';
    }

    public static function record(Session $session, int $userId, string $operation): void
    {
        $operation = self::normalizeOperation($operation);
        if ($operation === '') {
            return;
        }
        $session->set(self::KEY, ['user' => $userId, 'operation' => $operation, 'time' => time()]);
    }

    public static function onSecuritySensitiveOperationStatus(&$status, $operation, $session, $timeSinceAuth)
    {
        if ($status !== AuthManager::SEC_REAUTH) {
            return true;
        }
        $data = $session->get(self::KEY);
        if (! is_array($data) || ($data['operation'] ?? '') !== $operation) {
            return true;
        }
        if ((int) ($data['user'] ?? 0) !== $session->getUser()->getId()) {
            return true;
        }
        $threshold = self::threshold($operation);
        if ($threshold >= 0 && time() - (int) ($data['time'] ?? 0) <= $threshold) {
            $status = AuthManager::SEC_OK;
        }

        return true;
    }

    public static function hasPassword(UserIdentity $user): bool
    {
        if (! $user->isRegistered()) {
            return false;
        }
        $services = MediaWikiServices::getInstance();
        $hash = $services->getConnectionProvider()->getReplicaDatabase()->newSelectQueryBuilder()
            ->select('user_password')
            ->from('user')
            ->where(['user_id' => $user->getId()])
            ->caller(__METHOD__)
            ->fetchField();
        try {
            return ! ($services->getPasswordFactory()->newFromCiphertext($hash ?: null) instanceof InvalidPassword);
        } catch (\Exception) {
            return false;
        }
    }

    private static function threshold(string $operation): int
    {
        $thresholds = MediaWikiServices::getInstance()->getMainConfig()->get(MainConfigNames::ReauthenticateTime);
        $threshold = $thresholds[$operation] ?? $thresholds['default'] ?? 300;
        if (is_array($threshold)) {
            $threshold = $threshold[1];
        }

        return (int) $threshold;
    }
}
