<?php

namespace ZetaExtension\Description;

final class DescriptionHooks
{
    public static function onBeforePageDisplay($out, $skin): void
    {
        if (! self::isTarget($out)) {
            return;
        }

        $out->addMeta('og:type', 'article');

        $description = DescriptionExtractor::extract($out->getHTML(), $out->getTitle()->getText());
        if ($description === '') {
            return;
        }

        $out->addMeta('description', $description);
        $out->addMeta('og:description', $description);
    }

    private static function isTarget($out): bool
    {
        $title = $out->getTitle();

        return $title
            && $title->inNamespace(NS_MAIN)
            && $title->exists()
            && ! $title->isRedirect()
            && $out->isArticle()
            && $out->getActionName() === 'view'
            && $out->isRevisionCurrent()
            && ! $out->getRequest()->getCheck('diff');
    }
}
