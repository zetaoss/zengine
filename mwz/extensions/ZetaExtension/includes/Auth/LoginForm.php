<?php

namespace ZetaExtension\Auth;

use MediaWiki\Auth\AuthenticationRequest;
use MediaWiki\Auth\AuthManager;
use MediaWiki\Auth\PasswordAuthenticationRequest;
use MediaWiki\Context\RequestContext;
use MediaWiki\Html\Html;

final class LoginForm
{
    public static function change(array $requests, array &$formDescriptor, string $action): void
    {
        $context = RequestContext::getMain();
        $req = $context->getRequest();
        if ($action !== AuthManager::ACTION_LOGIN
            || ! AuthenticationRequest::getRequestByClass($requests, PasswordAuthenticationRequest::class)
            || ($req->getVal('force', '') !== '' && $context->getUser()->isRegistered())) {
            return;
        }

        $context->getOutput()->addModuleStyles('ext.zeta.login.styles');
        $providers = LoginMethods::enabledProviders();
        $names = array_map(static fn (string $provider): string => $context->msg('zeta-social-provider-'.$provider)->text(), $providers);

        if (isset($formDescriptor['rememberMe'])) {
            $formDescriptor['rememberMe']['default'] = true;
            if ($providers) {
                $formDescriptor['rememberMe']['help-message'] = ['zeta-login-remember-help', implode('·', $names)];
            }
        }
        if (! $providers) {
            return;
        }

        $returnto = ReturnTo::socialRoute($req->getVal('returnto', ''), $req->getVal('returntoquery', ''));
        $links = '';
        foreach ($providers as $i => $provider) {
            $links .= Html::element('a', [
                'class' => 'cdx-button cdx-button--fake-button cdx-button--fake-button--enabled zeta-login-'.$provider,
                'href' => '/auth/redirect/'.$provider.($returnto === '' ? '' : '?'.http_build_query(['returnto' => $returnto])),
            ], $context->msg('zeta-login-social-button', $names[$i])->text());
        }
        $formDescriptor['zetaSocial'] = [
            'type' => 'info',
            'raw' => true,
            'cssclass' => 'zeta-login-social',
            'default' => $links.Html::element('div', ['class' => 'zeta-login-or'], $context->msg('zeta-login-or')->text()),
            'weight' => -200,
        ];
    }
}
