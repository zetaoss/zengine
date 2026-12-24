<?php

namespace ZetaExtension\Auth;

use MediaWiki\Auth\AuthManager;
use MediaWiki\Html\Html;
use MediaWiki\MainConfigNames;
use MediaWiki\MediaWikiServices;
use MediaWiki\Session\Session;
use MediaWiki\Title\Title;

final class SocialReauth
{
    public const SESSION_KEY = 'zetaSocialAuth';

    public const LEVELS = [
        LoginMethods::OPERATION,
        'ChangeCredentials',
        'RemoveCredentials',
        'ChangeEmail',
        'BotPasswords',
        'OATHManage',
    ];

    public static function record(Session $session, int $userId, string $level, int $now): void
    {
        $data = $session->get(self::SESSION_KEY);
        if (! is_array($data) || ($data['user_id'] ?? 0) !== $userId) {
            $data = ['user_id' => $userId, 'levels' => []];
        }
        $data['levels'][$level] = $now;
        $session->set(self::SESSION_KEY, $data);
    }

    public static function recordLogin(Session $session, int $userId): void
    {
        self::record($session, $userId, LoginMethods::OPERATION, time());
    }

    public static function startLogin(Session $session, int $userId): void
    {
        if ($session->getUser()->getId() !== $userId) {
            $session->set('AuthManager:lastAuthTimestamps', []);
            $session->set('AuthManager:lastActionTimestamps', []);
        }
        $session->remove(self::SESSION_KEY);
        $session->set('AuthManager:lastAuthId', $userId);
    }

    public static function isFresh(int $authAt, ?int $lastActionAt, int|array $threshold, int $now): bool
    {
        if (is_array($threshold)) {
            [$maxSinceActionOrAuth, $maxSinceAuth] = $threshold;
        } else {
            $maxSinceAuth = $maxSinceActionOrAuth = $threshold;
        }
        $sinceAuth = max(0, $now - $authAt);
        $sinceAction = $lastActionAt === null ? PHP_INT_MAX : max(0, $now - $lastActionAt);

        if ($maxSinceAuth >= 0 && $sinceAuth > $maxSinceAuth) {
            return false;
        }
        if ($maxSinceActionOrAuth >= 0 && min($sinceAction, $sinceAuth) > $maxSinceActionOrAuth) {
            return false;
        }

        return true;
    }

    public static function onSecuritySensitiveOperationStatus(&$status, $operation, $session, $timeSinceAuth)
    {
        if ($status !== AuthManager::SEC_REAUTH) {
            return true;
        }
        $userId = $session->getUser()->getId();
        $data = $session->get(self::SESSION_KEY);
        if ($userId < 1 || ! is_array($data) || ($data['user_id'] ?? 0) !== $userId) {
            return true;
        }
        if ($session->get('AuthManager:lastAuthId') !== $userId) {
            return true;
        }
        $authAt = $data['levels'][$operation] ?? null;
        if (! is_int($authAt)) {
            return true;
        }
        $thresholds = MediaWikiServices::getInstance()->getMainConfig()->get(MainConfigNames::ReauthenticateTime);
        $threshold = $thresholds[$operation] ?? $thresholds['default'] ?? null;
        if ($threshold === null) {
            return true;
        }
        $lastAction = $session->get('AuthManager:lastActionTimestamps', [])[$operation] ?? null;
        if (self::isFresh($authAt, is_int($lastAction) ? $lastAction : null, $threshold, time())) {
            $status = AuthManager::SEC_OK;
        }

        return true;
    }

    public static function onSpecialPageAfterExecute($special, $subPage)
    {
        if (! $special instanceof \SpecialUserLogin) {
            return;
        }
        $req = $special->getRequest();
        $level = $req->getVal('force', '');
        $user = $special->getUser();
        if (! in_array($level, self::LEVELS, true) || ! $user->isRegistered()) {
            return;
        }
        $db = MediaWikiServices::getInstance()->getConnectionProvider()->getReplicaDatabase();
        $providers = [];
        foreach (LoginMethods::socials($db, $user->getId()) as $s) {
            if ($s['usable']) {
                $providers[$s['provider']] = true;
            }
        }
        if (! $providers) {
            return;
        }

        $returnto = '';
        $target = $req->getVal('returnto', '');
        if (str_starts_with($target, ':/') && ! str_starts_with($target, '://')) {
            $returnto = $target;
        } elseif ($target !== '') {
            $title = Title::newFromText($target);
            if ($title) {
                $returnto = ':'.$title->getLocalURL($req->getVal('returntoquery', ''));
            }
        }
        $links = [];
        foreach (array_keys($providers) as $provider) {
            $href = '/auth/redirect/'.$provider.'?'.http_build_query([
                'mode' => 'reauth',
                'level' => $level,
                'returnto' => $returnto,
            ]);
            $links[] = Html::element('a', ['class' => 'cdx-button cdx-button--fake-button cdx-button--fake-button--enabled', 'href' => $href],
                $special->msg('zeta-reauth-social-button', $special->msg('zeta-social-provider-'.$provider)->text())->text());
        }
        $special->getOutput()->addHTML(Html::rawElement('div', ['class' => 'zeta-reauth-social', 'style' => 'margin-top: 1.5em'],
            Html::element('p', [], $special->msg('zeta-reauth-social-intro')->text()).implode(' ', $links)));
    }
}
