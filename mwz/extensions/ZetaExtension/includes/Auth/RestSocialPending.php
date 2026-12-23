<?php

namespace ZetaExtension\Auth;

use MediaWiki\Rest\Response;
use MediaWiki\Rest\SimpleHandler;
use Wikimedia\ParamValidator\ParamValidator;

class RestSocialPending extends SimpleHandler
{
    public function execute(): Response
    {
        $token = (string) ($this->getValidatedBody()['join_token'] ?? '');
        $join = preg_match('/^[a-f0-9]{64}$/D', $token) ? $this->popJoin('socialjoin:'.$token) : null;
        if ($join === null) {
            $res = $this->getResponseFactory()->createJson(['status' => 'error', 'code' => 'invalid_token']);
            $res->setStatus(403);
            $res->setHeader('Cache-Control', 'no-store');

            return $res;
        }

        $res = $this->getResponseFactory()->createJson(['status' => 'success']);
        $res->setHeader('Cache-Control', 'no-store');
        SocialPending::create($res, $join);
        SocialBind::clear($res);

        return $res;
    }

    private function popJoin(string $key): ?array
    {
        $redis = PersistRedis::connect();
        $raw = $redis->get($key);
        $join = is_string($raw) ? json_decode($raw, true) : null;
        if (! is_array($join) || ! SocialBind::matches($this->getRequest(), $join)) {
            return null;
        }

        return $redis->getDel($key) === $raw ? $join : null;
    }

    public function getBodyParamSettings(): array
    {
        return [
            'join_token' => [
                self::PARAM_SOURCE => 'body',
                ParamValidator::PARAM_TYPE => 'string',
                ParamValidator::PARAM_REQUIRED => true,
            ],
        ];
    }
}
