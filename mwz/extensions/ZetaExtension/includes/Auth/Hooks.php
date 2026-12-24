<?php

namespace ZetaExtension\Auth;

class Hooks
{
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
        if ($special instanceof \SpecialUserLogin) {
            // MediaWiki uses `force` for security-sensitive reauthentication, and
            // `login-continue` for the step after the password, such as a two-factor code.
            // Keep those requests on the native login page so AuthManager can handle them.
            $req = $special->getRequest();
            if ($req->getVal('force', '') !== '' || $req->getVal('authAction', '') === 'login-continue') {
                return true;
            }

            return self::redirectWithReturnTo($special, '/login');
        }

        if ($special instanceof \SpecialUserLogout) {
            return self::redirectWithReturnTo($special, '/logout');
        }

        return true;
    }

    public static function onAuthChangeFormFields($requests, $fieldInfo, &$formDescriptor, $action): void
    {
        $out = \RequestContext::getMain()->getOutput();
        if ($action === 'login-continue' && isset($fieldInfo['auth_info'])) {
            $out->addModules('ext.webauthn.login');
        }
        if (isset($fieldInfo['newModule'])) {
            $out->addInlineStyle('.emptyPortlet { display: none; }');
        }
    }

    public static function onPostLoginRedirect($returnTo, $returnToQuery, $type)
    {
        return self::returnTo();
    }

    public static function onUserLoggedIn($user): void
    {
        $user->touch();
        $user->debouncedDBTouch();
        SocialReauth::recordLogin(\RequestContext::getMain()->getRequest()->getSession(), $user->getId());
    }

    public static function onUserLogoutComplete($user, $inject_html, $old_name)
    {
        return self::returnTo();
    }

    private static function returnTo()
    {
        $target = (string) (\RequestContext::getMain()->getRequest()->getVal('returnto', ''));
        if (str_starts_with($target, ':/') && ! str_starts_with($target, '://')) {
            header('Location: '.substr($target, 1));
            exit;
        }

        return true;
    }
}
