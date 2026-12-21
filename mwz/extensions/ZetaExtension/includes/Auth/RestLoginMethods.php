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
        if (! LoginMethods::reauthOk()) {
            return $this->fail('reauth_required', 403);
        }
        $body = $this->getValidatedBody() ?? [];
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
            'email_set' => $user->getEmail() !== '',
            'email_confirmed' => $user->isEmailConfirmed(),
            'reauth_ok' => LoginMethods::reauthOk(),
            'history' => LoginMethods::history($user),
        ]);
        $res->setHeader('Cache-Control', 'no-store');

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
            'id' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'integer',
                ParamValidator::PARAM_REQUIRED => false,
                ParamValidator::PARAM_DEFAULT => 0,
            ],
        ];
    }
}
