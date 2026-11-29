<?php

namespace ZetaExtension\VisualEditor;

final class VisualEditorHooks
{
    public static function onVisualEditorBeforeEditor($output, $skin): bool
    {
        return $output->getAuthority()->isAllowed('edit');
    }
}
