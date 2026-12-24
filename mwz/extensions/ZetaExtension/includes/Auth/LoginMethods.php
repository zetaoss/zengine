<?php

namespace ZetaExtension\Auth;

use MediaWiki\Auth\AuthManager;
use MediaWiki\Auth\PasswordAuthenticationRequest;
use MediaWiki\Context\RequestContext;
use MediaWiki\Logging\LogEntryBase;
use MediaWiki\Logging\ManualLogEntry;
use MediaWiki\MediaWikiServices;
use MediaWiki\Session\SessionManager;
use MediaWiki\User\User;
use Wikimedia\Rdbms\IDatabase;

final class LoginMethods
{
    public const OPERATION = 'ZetaLoginMethods';

    public const PROVIDERS = ['google', 'github', 'facebook'];

    public static function hasPasswordHash(?string $hash): bool
    {
        $hash = (string) $hash;

        return $hash !== '' && ! str_starts_with($hash, ':null:');
    }

    public static function enabledProviders(): array
    {
        return array_values(array_filter(self::PROVIDERS, static function (string $provider): bool {
            $prefix = strtoupper($provider);

            return trim((string) getenv($prefix.'_CLIENT_ID')) !== '' && trim((string) getenv($prefix.'_CLIENT_SECRET')) !== '';
        }));
    }

    public static function unusableReason(string $provider, ?string $deauthorizedAt, array $enabledProviders): ?string
    {
        if (! in_array($provider, $enabledProviders, true)) {
            return 'disabled';
        }

        return $deauthorizedAt === null ? null : 'deauthorized';
    }

    public static function countUsableMethods(bool $hasPassword, array $socials, ?int $excludeSocialId = null): int
    {
        $count = $hasPassword ? 1 : 0;
        foreach ($socials as $social) {
            if ($social['usable'] && $social['id'] !== $excludeSocialId) {
                $count++;
            }
        }

        return $count;
    }

    public static function unlinkError(bool $hasPassword, array $socials, int $userSocialId): ?string
    {
        if (! in_array($userSocialId, array_column($socials, 'id'), true)) {
            return 'not_found';
        }

        return self::countUsableMethods($hasPassword, $socials, $userSocialId) < 1 ? 'last_method' : null;
    }

    public static function passwordRemoveError(bool $hasPassword, array $socials): ?string
    {
        if (! $hasPassword) {
            return 'no_password';
        }

        return self::countUsableMethods(false, $socials) < 1 ? 'last_method' : null;
    }

    public static function isSocialId(string $socialId): bool
    {
        return preg_match('/^[1-9][0-9]{0,24}$/D', $socialId) === 1;
    }

    public static function isLinkable(object $row, string $provider): bool
    {
        return strtolower((string) $row->provider) === $provider && $row->deleted_at === null && $row->deauthorized_at === null;
    }

    public static function linkError(?int $ownerId, int $userId, string $provider, array $socials): ?string
    {
        if ($ownerId !== null) {
            return $ownerId === $userId ? null : 'linked_elsewhere';
        }
        foreach ($socials as $social) {
            if ($social['provider'] === $provider) {
                return 'provider_already_linked';
            }
        }

        return null;
    }

    public static function socials(IDatabase $db, int $userId, bool $forUpdate = false): array
    {
        $qb = $db->newSelectQueryBuilder()
            ->select(['id', 'provider', 'deauthorized_at'])
            ->from('user_social')
            ->where(['user_id' => $userId, 'deleted_at' => null])
            ->orderBy('id')
            ->caller(__METHOD__);
        if ($forUpdate) {
            $qb->forUpdate();
        }
        $enabled = self::enabledProviders();
        $out = [];
        foreach ($qb->fetchResultSet() as $row) {
            $provider = strtolower((string) $row->provider);
            $reason = self::unusableReason($provider, $row->deauthorized_at === null ? null : (string) $row->deauthorized_at, $enabled);
            $out[] = [
                'id' => (int) $row->id,
                'provider' => $provider,
                'usable' => $reason === null,
                'reason' => $reason,
            ];
        }

        return $out;
    }

    public static function isUsableLink(IDatabase $db, int $userSocialId, int $userId): bool
    {
        if ($userSocialId < 1 || $userId < 1) {
            return false;
        }

        $provider = $db->newSelectQueryBuilder()
            ->select('provider')
            ->from('user_social')
            ->where([
                'id' => $userSocialId,
                'user_id' => $userId,
                'deleted_at' => null,
                'deauthorized_at' => null,
            ])
            ->caller(__METHOD__)
            ->fetchField();

        return is_string($provider) && self::unusableReason(strtolower($provider), null, self::enabledProviders()) === null;
    }

    public static function status(User $user): array
    {
        $db = MediaWikiServices::getInstance()->getConnectionProvider()->getPrimaryDatabase();
        $hash = $db->newSelectQueryBuilder()
            ->select('user_password')
            ->from('user')
            ->where(['user_id' => $user->getId()])
            ->caller(__METHOD__)
            ->fetchField();

        return [
            'has_password' => self::hasPasswordHash(is_string($hash) ? $hash : null),
            'socials' => self::socials($db, $user->getId()),
        ];
    }

    public static function unlink(User $user, int $userSocialId): ?string
    {
        return self::change($user, 'unlink', static function (IDatabase $db, bool $hasPassword, array $socials) use ($user, $userSocialId) {
            $error = self::unlinkError($hasPassword, $socials, $userSocialId);
            if ($error !== null) {
                return ['error' => $error];
            }
            $provider = $socials[array_search($userSocialId, array_column($socials, 'id'), true)]['provider'];
            $db->newDeleteQueryBuilder()
                ->deleteFrom('user_social')
                ->where(['id' => $userSocialId, 'user_id' => $user->getId()])
                ->caller(__METHOD__)
                ->execute();

            return ['provider' => $provider];
        });
    }

    public static function link(User $user, string $provider, string $socialId, string $pending): ?string
    {
        return self::change($user, 'link', static function (IDatabase $db, bool $hasPassword, array $socials) use ($user, $provider, $socialId, $pending) {
            if (! in_array($provider, self::enabledProviders(), true)) {
                return ['error' => 'provider_disabled'];
            }
            if (! self::isSocialId($socialId)) {
                return ['error' => 'not_found'];
            }
            $row = $db->newSelectQueryBuilder()
                ->select(['user_id', 'provider', 'deleted_at', 'deauthorized_at'])
                ->from('user_social')->where(['provider' => $provider, 'social_id' => $socialId])
                ->caller(__METHOD__)->fetchRow();
            if ($row && ! self::isLinkable($row, $provider)) {
                return ['error' => 'not_found'];
            }
            $ownerId = $row && $row->user_id !== null ? (int) $row->user_id : null;
            $error = self::linkError($ownerId, $user->getId(), $provider, $socials);
            if ($error !== null) {
                return ['error' => $error];
            }
            if ($ownerId !== null) {
                return ['unchanged' => true];
            }
            if (self::claim($db, $provider, $socialId, $user->getId()) === null) {
                return ['error' => 'linked_elsewhere'];
            }
            if (! SocialPending::isCurrent($provider, $socialId, $pending)) {
                return ['error' => 'invalid_token'];
            }

            return ['provider' => $provider];
        });
    }

    public static function claim(IDatabase $db, string $provider, string $socialId, int $userId): ?int
    {
        if (! in_array($provider, self::PROVIDERS, true) || ! self::isSocialId($socialId) || $userId < 1) {
            return null;
        }
        $db->newInsertQueryBuilder()
            ->insertInto('user_social')
            ->ignore()
            ->row(['provider' => $provider, 'social_id' => $socialId, 'user_id' => $userId])
            ->caller(__METHOD__)
            ->execute();
        if ($db->affectedRows() === 1) {
            return $db->insertId();
        }
        $db->newUpdateQueryBuilder()
            ->update('user_social')
            ->set(['user_id' => $userId])
            ->where(['provider' => $provider, 'social_id' => $socialId, 'user_id' => null, 'deleted_at' => null, 'deauthorized_at' => null])
            ->caller(__METHOD__)
            ->execute();
        if ($db->affectedRows() !== 1) {
            return null;
        }

        return (int) $db->newSelectQueryBuilder()
            ->select('id')
            ->from('user_social')
            ->where(['provider' => $provider, 'social_id' => $socialId])
            ->caller(__METHOD__)
            ->fetchField();
    }

    public static function removePassword(User $user): ?string
    {
        return self::change($user, 'password-remove', static function (IDatabase $db, bool $hasPassword, array $socials) use ($user) {
            $error = self::passwordRemoveError($hasPassword, $socials);
            if ($error !== null) {
                return ['error' => $error];
            }
            $req = new PasswordAuthenticationRequest;
            $req->action = AuthManager::ACTION_REMOVE;
            $req->username = $user->getName();
            $req->password = null;
            $req->retype = null;
            $authManager = MediaWikiServices::getInstance()->getAuthManager();
            $status = $authManager->allowsAuthenticationDataChange($req, false);
            if (! $status->isGood()) {
                return ['error' => 'not_allowed'];
            }
            $authManager->changeAuthenticationData($req);

            return ['provider' => null];
        });
    }

    private static function change(User $user, string $action, callable $apply): ?string
    {
        $services = MediaWikiServices::getInstance();
        $db = $services->getConnectionProvider()->getPrimaryDatabase();
        $userId = $user->getId();

        $db->startAtomic(__METHOD__, IDatabase::ATOMIC_CANCELABLE);
        try {
            $hash = $db->newSelectQueryBuilder()
                ->select('user_password')
                ->from('user')
                ->where(['user_id' => $userId])
                ->forUpdate()
                ->caller(__METHOD__)
                ->fetchField();
            if ($hash === false) {
                $db->cancelAtomic(__METHOD__);

                return 'not_found';
            }
            $result = $apply($db, self::hasPasswordHash((string) $hash), self::socials($db, $userId, true));
            if (isset($result['error'])) {
                $db->cancelAtomic(__METHOD__);

                return $result['error'];
            }
            if (! empty($result['unchanged'])) {
                $db->endAtomic(__METHOD__);

                return null;
            }
            $entry = new ManualLogEntry('loginmethods', $action);
            $entry->setPerformer($user);
            $entry->setTarget($user->getUserPage());
            $entry->setParameters(['4::provider' => (string) ($result['provider'] ?? '')]);
            $entry->insert($db);
            $db->endAtomic(__METHOD__);
        } catch (\Throwable $e) {
            $db->cancelAtomic(__METHOD__);
            throw $e;
        }

        self::afterChange($user, $action, (string) ($result['provider'] ?? ''));

        return null;
    }

    private static function afterChange(User $user, string $action, string $provider): void
    {
        $session = RequestContext::getMain()->getRequest()->getSession();
        SessionManager::singleton()->invalidateSessionsForUser($user);
        $session->setUser($user);
        $session->resetId();
        if ($action !== 'unlink') {
            MediaWikiServices::getInstance()->getAuthManager()->securitySensitiveOperationDone(self::OPERATION);
        }

        if ($user->isEmailConfirmed()) {
            $ctx = RequestContext::getMain();
            $user->sendMail(
                $ctx->msg('zeta-loginmethods-mail-subject')->text(),
                $ctx->msg(
                    'zeta-loginmethods-mail-body-'.$action,
                    $user->getName(),
                    $provider === '' ? '' : $ctx->msg('zeta-social-provider-'.$provider)->text()
                )->text()
            );
        }
    }

    public static function history(User $user, int $limit = 10): array
    {
        $services = MediaWikiServices::getInstance();
        $db = $services->getConnectionProvider()->getReplicaDatabase();
        $actorId = $services->getActorNormalization()->findActorId($user, $db);
        if (! $actorId) {
            return [];
        }
        $rows = $db->newSelectQueryBuilder()
            ->select(['log_action', 'log_timestamp', 'log_params'])
            ->from('logging')
            ->where(['log_type' => 'loginmethods', 'log_actor' => $actorId])
            ->orderBy('log_timestamp', 'DESC')
            ->limit($limit)
            ->caller(__METHOD__)
            ->fetchResultSet();
        $out = [];
        foreach ($rows as $row) {
            $params = LogEntryBase::extractParams((string) $row->log_params) ?: [];
            $out[] = [
                'action' => (string) $row->log_action,
                'timestamp' => wfTimestamp(TS_ISO_8601, $row->log_timestamp),
                'provider' => (string) ($params['4::provider'] ?? ''),
            ];
        }

        return $out;
    }

    public static function reauthOk(): bool
    {
        return MediaWikiServices::getInstance()->getAuthManager()
            ->securitySensitiveOperationStatus(self::OPERATION) === AuthManager::SEC_OK;
    }
}
