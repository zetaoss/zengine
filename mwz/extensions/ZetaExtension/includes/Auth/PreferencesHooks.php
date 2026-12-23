<?php

namespace ZetaExtension\Auth;

use MediaWiki\Html\Html;

final class PreferencesHooks
{
    private const TAB_SCRIPT = "if(!location.hash.startsWith('#mw-'))location.hash='mw-prefsection-loginmethods'";

    public static function onSpecialPageBeforeExecute($special, $subPage): void
    {
        if ($special->getName() !== 'Preferences') {
            return;
        }
        $request = $special->getRequest();
        if ($request->getCheck('zeta-loginmethods') || $request->getCheck('zeta-link')) {
            $special->getOutput()->addHeadItem('zeta-loginmethods-tab', Html::inlineScript(self::TAB_SCRIPT));
        }
    }

    public static function onGetPreferences($user, &$preferences): void
    {
        $preferences['zeta-loginmethods'] = [
            'type' => 'info',
            'raw' => true,
            'default' => '<div id="zeta-loginmethods"></div>',
            'section' => 'loginmethods',
        ];
    }
}
