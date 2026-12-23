<?php

namespace ZetaExtension\Auth;

use MediaWiki\Rest\Handler;
use MediaWiki\Rest\Response;
use MediaWiki\Rest\TokenAwareHandlerTrait;
use MediaWiki\User\User;
use Wikimedia\ParamValidator\ParamValidator;

class RestLoginMethods extends Handler
{
    use TokenAwareHandlerTrait;

    public function execute()
    {
        $user = $this->currentUser();
        if (! $user) {
            return $this->fail('not_logged_in', 401);
        }
        $action = $this->getConfig()['zetaAction'] ?? 'status';
        if ($action === 'status') {
            return $this->statusResponse($user);
        }

        $this->validateToken();
        $body = $this->getValidatedBody() ?? [];
        if ($action === 'pending-confirm') {
            return $this->confirmPending($user);
        }
        if ($action === 'link' && ! ($body['pending'] ?? false)) {
            return $this->link($user, (string) ($body['link_token'] ?? ''));
        }
        if (! LoginMethods::reauthOk()) {
            return $this->fail('reauth_required', 403);
        }
        if ($action === 'link') {
            return $this->linkPending($user, (string) ($body['confirm_id'] ?? ''));
        }
        $error = match ($action) {
            'unlink' => LoginMethods::unlink($user, (int) ($body['id'] ?? 0)),
            'password-remove' => LoginMethods::removePassword($user),
            default => 'unknown_action',
        };
        if ($error !== null) {
            return $this->fail($error, $error === 'not_found' ? 404 : 409);
        }

        return $this->statusResponse($user);
    }

    private function currentUser(): ?User
    {
        $user = $this->getSession()->getUser();

        return $user->isRegistered() ? $user : null;
    }

    private function statusResponse(User $user): Response
    {
        $status = LoginMethods::status($user);
        $res = $this->getResponseFactory()->createJson([
            'status' => 'success',
            'user_name' => $user->getName(),
            'has_password' => $status['has_password'],
            'socials' => $status['socials'],
            'enabled_providers' => LoginMethods::enabledProviders(),
            'email_set' => $user->getEmail() !== '',
            'email_confirmed' => $user->isEmailConfirmed(),
            'reauth_ok' => LoginMethods::reauthOk(),
            'history' => LoginMethods::history($user),
        ]);
        $res->setHeader('Cache-Control', 'no-store');

        return $res;
    }

    private function link(User $user, string $token): Response
    {
        if (! preg_match('/^[a-f0-9]{64}$/D', $token)) {
            return $this->fail('invalid_token', 403);
        }
        $redis = PersistRedis::connect();
        $key = 'sociallink:'.$token;
        $raw = $redis->get($key);
        $payload = is_string($raw) ? json_decode($raw, true) : null;
        if (! is_array($payload) || ! SocialBind::matches($this->getRequest(), $payload)
            || (int) ($payload['user_id'] ?? 0) !== $user->getId()) {
            return $this->fail('invalid_token', 403);
        }
        $consumed = $redis->getDel($key);
        if (! is_string($consumed) || $consumed !== $raw) {
            return $this->fail('invalid_token', 403);
        }
        if (! LoginMethods::reauthOk()) {
            return $this->fail('reauth_required', 403);
        }
        $error = LoginMethods::link($user, (int) ($payload['user_social_id'] ?? 0), (string) ($payload['provider'] ?? ''));
        if ($error !== null) {
            return $this->fail($error, 409);
        }
        $res = $this->statusResponse($user);
        SocialBind::clear($res);

        return $res;
    }

    private function confirmPending(User $user): Response
    {
        $result = SocialPending::confirm($this->getRequest(), $user->getId());
        if (isset($result['error'])) {
            return $this->failPending($result['error']);
        }
        $res = $this->getResponseFactory()->createJson([
            'status' => 'success',
            'user_name' => $user->getName(),
            'provider' => $result['record']['provider'],
            'display_label' => $result['record']['display_label'],
            'confirm_id' => $result['record']['confirm_id'],
        ]);
        $res->setHeader('Cache-Control', 'no-store');

        return $res;
    }

    private function linkPending(User $user, string $confirmId): Response
    {
        $result = SocialPending::consume($this->getRequest(), $user->getId(), $confirmId);
        if (isset($result['error'])) {
            return $this->failPending($result['error']);
        }
        $error = LoginMethods::link($user, (int) $result['record']['user_social_id'], $result['record']['provider']);
        $res = $error === null ? $this->statusResponse($user) : $this->fail($error, 409);
        SocialPending::clear($res);

        return $res;
    }

    private function failPending(string $code): Response
    {
        $res = $this->fail($code, 409);
        if ($code !== 'stale_confirmation') {
            SocialPending::clear($res);
        }

        return $res;
    }

    private function fail(string $code, int $status): Response
    {
        $res = $this->getResponseFactory()->createJson(['status' => 'error', 'code' => $code]);
        $res->setStatus($status);
        $res->setHeader('Cache-Control', 'no-store');

        return $res;
    }

    public function needsWriteAccess()
    {
        return ($this->getConfig()['zetaAction'] ?? 'status') !== 'status';
    }

    public function getBodyParamSettings(): array
    {
        if (($this->getConfig()['zetaAction'] ?? 'status') === 'status') {
            return [];
        }

        return $this->getTokenParamDefinition() + [
            'link_token' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'string',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => '',
            ],
            'pending' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'boolean',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => false,
            ],
            'confirm_id' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'string',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => '',
            ],
            'id' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'integer',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => 0,
            ],
        ];
    }
}
