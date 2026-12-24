<?php

namespace ZetaExtension\Auth;

use MediaWiki\MediaWikiServices;
use MediaWiki\Rest\Response;
use MediaWiki\Rest\SimpleHandler;
use Wikimedia\ParamValidator\ParamValidator;

class RestSocialBridge extends SimpleHandler
{
    public function execute()
    {
        $qp = $this->getRequest()->getQueryParams();
        $token = (string) ($qp['token'] ?? '');

        if ($token === '') {
            return $this->error('missing token', 400);
        }

        $payload = $this->popPayload($token);
        if (! $payload) {
            return $this->error('invalid token', 403);
        }
        if (! SocialBind::matches($this->getRequest(), $payload)) {
            return $this->error('token was issued to another browser', 403);
        }

        $userId = (int) ($payload['user_id'] ?? 0);
        $userSocialId = (int) ($payload['user_social_id'] ?? 0);
        if ($userId < 1) {
            return $this->error('invalid user_id', 403);
        }

        $services = MediaWikiServices::getInstance();
        $db = $services->getConnectionProvider()->getPrimaryDatabase();
        if (! LoginMethods::isUsableLink($db, $userSocialId, $userId)) {
            return $this->error('social link is no longer valid', 403);
        }
        $identity = $services->getUserIdentityLookup()->getUserIdentityByUserId($userId);
        if (! $identity) {
            return $this->error('user not found', 404);
        }
        $user = $services->getUserFactory()->newFromUserIdentity($identity);

        $session = $this->getSession();
        if (! empty($payload['reauth'])) {
            $level = (string) ($payload['level'] ?? '');
            if (! in_array($level, SocialReauth::LEVELS, true) || $session->getUser()->getId() !== $userId) {
                return $this->error('reauthentication does not match this session', 403);
            }
            $session->resetId();
            $session->resetAllTokens();
            $session->set('AuthManager:lastAuthId', $userId);
            SocialReauth::record($session, $userId, $level, time());
            $session->persist();
        } else {
            SocialReauth::startLogin($session, $userId);
            $session->resetId();
            $session->resetAllTokens();
            $session->setUser($user);
            $session->setRememberUser(true);
            SocialReauth::recordLogin($session, $userId);
            $session->persist();
            $user->invalidateCache();
            $user->debouncedDBTouch();
        }

        $returnto = (string) ($payload['returnto'] ?? '');
        $location = $this->buildReturntoLocation($returnto);

        $res = new Response;
        $res->setStatus(303);
        $res->setHeader('Location', $location);
        SocialBind::clear($res);

        return $res;
    }

    private function error(string $message, int $status): Response
    {
        $res = $this->getResponseFactory()->createJson(['status' => 'error', 'message' => $message]);
        $res->setStatus($status);

        return $res;
    }

    public function getAllowedParams()
    {
        return [
            'token' => [
                ParamValidator::PARAM_TYPE => 'string',
                ParamValidator::PARAM_REQUIRED => true,
            ],
        ];
    }

    private function buildReturntoLocation(string $returnto): string
    {
        $returnto = trim($returnto);
        if ($returnto === '') {
            return '/';
        }

        if (str_starts_with($returnto, ':')) {
            $route = substr($returnto, 1);
            if ($route !== '' && $route[0] === '/' && ! str_starts_with($route, '//')) {
                return preg_replace_callback('/[^\x21-\x7E]+/', static fn ($m) => rawurlencode($m[0]), $route);
            }
        }

        $returnto = str_replace(' ', '_', $returnto);
        $encoded = implode('/', array_map(
            static fn ($seg) => rawurlencode($seg),
            explode('/', $returnto)
        ));

        return '/wiki/'.$encoded;
    }

    private function popPayload(string $token): ?array
    {
        $redis = PersistRedis::connect();

        $raw = $redis->getDel("mwbridge:{$token}");
        if (! is_string($raw) || $raw === '') {
            return null;
        }

        $data = json_decode($raw, true);

        return is_array($data) ? $data : null;
    }
}
