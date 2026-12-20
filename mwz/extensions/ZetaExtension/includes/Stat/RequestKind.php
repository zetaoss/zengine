<?php

namespace ZetaExtension\Stat;

use MediaWiki\Context\RequestContext;

final class RequestKind
{
    private const HEADER = 'X-Zeta-Kind';

    public static function sendHeader(): void
    {
        if (MW_ENTRY_POINT === 'cli') {
            return;
        }
        $request = RequestContext::getMain()->getRequest();
        $params = $request->getValues('action', 'paction', 'wpPreview', 'wpDiff');
        $path = (string) parse_url($request->getRequestURL(), PHP_URL_PATH);
        if (self::isEdit(MW_ENTRY_POINT, $request->getMethod(), $params, $path)) {
            $request->response()->header(self::HEADER.': edit');
        }
    }

    public static function isEdit(string $entryPoint, string $method, array $params, string $path): bool
    {
        $action = $params['action'] ?? '';

        return match ($entryPoint) {
            'api' => $method === 'POST'
                && ($action === 'edit' || ($action === 'visualeditoredit' && ($params['paction'] ?? '') === 'save')),
            'index' => $method === 'POST' && $action === 'submit'
                && ! isset($params['wpPreview']) && ! isset($params['wpDiff']),
            'rest' => ($method === 'POST' && preg_match('#/rest\.php/v1/page$#', $path) === 1)
                || ($method === 'PUT' && preg_match('#/rest\.php/v1/page/[^/]+$#', $path) === 1),
            default => false,
        };
    }
}
