<?php

namespace ZetaExtension\Auth;

final class PreferencesHooks
{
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
