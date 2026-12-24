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
        if ($action === 'link') {
            return $this->link($user, (string) ($body['link_token'] ?? ''));
        }
        if ($action !== 'unlink' && ! LoginMethods::reauthOk()) {
            return $this->fail('reauth_required', 403);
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
        if (! is_array($payload) || ! SocialBind::matches($this->getRequest(), $payload, SocialBind::LINK)
            || (int) ($payload['user_id'] ?? 0) !== $user->getId()) {
            return $this->fail('invalid_token', 403);
        }
        if (! LoginMethods::reauthOk()) {
            return $this->fail('reauth_required', 403);
        }
        $consumed = $redis->getDel($key);
        if (! is_string($consumed) || $consumed !== $raw) {
            return $this->fail('invalid_token', 403);
        }
        $error = LoginMethods::link($user, (string) ($payload['provider'] ?? ''), (string) ($payload['social_id'] ?? ''), (string) ($payload['pending'] ?? ''));
        if ($error !== null) {
            return $this->fail($error, $error === 'invalid_token' ? 403 : 409);
        }
        $res = $this->statusResponse($user);
        SocialBind::clear($res, SocialBind::LINK);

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
            'id' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'integer',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => 0,
            ],
        ];
    }
}
