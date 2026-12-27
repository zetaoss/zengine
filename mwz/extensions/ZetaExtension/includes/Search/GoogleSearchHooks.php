<?php

namespace ZetaExtension\Search;

use MediaWiki\Html\Html;

final class GoogleSearchHooks
{
    public static function onSpecialSearchResultsAppend($specialSearch, $output, $term): void
    {
        $engineId = trim((string) $output->getConfig()->get('ZetaGoogleSearchEngineId'));
        $query = trim((string) $term);
        if ($engineId === '' || $query === '') {
            return;
        }

        $output->addModuleStyles('ext.zeta.googleSearch.styles');
        $output->addModules('ext.zeta.googleSearch');
        $output->addHTML(Html::rawElement(
            'section',
            ['id' => 'zeta-google-search', 'data-engine-id' => $engineId, 'data-query' => $query],
            Html::element('h2', [], $output->msg('zeta-google-search-title')->text())
            .Html::element('div', ['class' => 'zeta-google-search-results'], $output->msg('zeta-google-search-loading')->text())
        ));
    }
}
