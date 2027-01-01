<?php

namespace ZetaExtension\Auth;

use MediaWiki\MediaWikiServices;

class Hooks
{
    private const LOGIN_ERRORS = ['social_auth_failed', 'invalid_social_id', 'social_link_failed', 'social_reauth_mismatch'];

    private static ?string $loginRoute = null;

    private static function redirectWithReturnTo($special, string $path): bool
    {
        $req = $special->getRequest();
        $returnto = $req->getVal('returnto', '');
        $returntoquery = $req->getVal('returntoquery', '');

        $query = [];
        if ($returnto !== '') {
            $query['returnto'] = $returnto;
        }
        if ($returntoquery !== '') {
            $query['returntoquery'] = $returntoquery;
        }

        $target = $path;
        if (! empty($query)) {
            $separator = str_contains($path, '?') ? '&' : '?';
            $target .= $separator.http_build_query($query);
        }

        $special->getOutput()->redirect($target);

        return false;
    }

    public static function onSpecialPageBeforeExecute($special, $subPage)
    {
        if ($special instanceof \SpecialUserLogout) {
            return self::redirectWithReturnTo($special, '/logout');
        }

        return true;
    }

    public static function onAuthChangeFormFields($requests, $fieldInfo, &$formDescriptor, $action): void
    {
        $out = \RequestContext::getMain()->getOutput();
        LoginForm::change($requests, $formDescriptor, $action);
        if ($action === 'login-continue' && isset($fieldInfo['auth_info'])) {
            $out->addModules('ext.webauthn.login');
        }
        if (isset($fieldInfo['newModule'])) {
            $out->addInlineStyle('.emptyPortlet { display: none; }');
        }
    }

    public static function onPostLoginRedirect($returnTo, $returnToQuery, $type): void
    {
        $returnTo = (string) $returnTo;
        $direct = $type === 'successredirect';
        $route = $direct && $returnTo === '' ? '/' : ReturnTo::route($returnTo, is_array($returnToQuery) ? wfArrayToCgi($returnToQuery) : (string) $returnToQuery);
        if ($route === null) {
            return;
        }
        if ($direct) {
            self::$loginRoute = $route;
        } elseif ($type === 'signup' || $type === 'success') {
            \RequestContext::getMain()->getOutput()->redirect(self::expand($route));
        }
    }

    public static function onBeforePageRedirect($out, &$redirect, &$code): void
    {
        if (self::$loginRoute !== null) {
            $redirect = self::expand(self::$loginRoute);
        }
    }

    public static function onLoginFormValidErrorMessages(array &$messages): void
    {
        foreach (self::LOGIN_ERRORS as $code) {
            $messages[] = 'zeta-login-error-'.$code;
        }
    }

    public static function onMessageCacheFetchOverrides(array &$keys): void
    {
        $keys['login-throttled'] = 'zeta-login-throttled';
    }

    private static function expand(string $route): string
    {
        return (string) MediaWikiServices::getInstance()->getUrlUtils()->expand($route, PROTO_CURRENT);
    }

    public static function onUserLoggedIn($user): void
    {
        $user->touch();
        $user->debouncedDBTouch();
        SocialReauth::recordLogin(\RequestContext::getMain()->getRequest()->getSession(), $user->getId());
    }
}
