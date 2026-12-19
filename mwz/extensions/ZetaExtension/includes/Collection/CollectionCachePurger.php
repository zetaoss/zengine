<?php

namespace ZetaExtension\Collection;

use MediaWiki\Cache\HTMLCacheUpdater;
use MediaWiki\MediaWikiServices;

final class CollectionCachePurger
{
    private const BATCH_SIZE = 500;

    /**
     * Return member page IDs whose cached HTML should be purged after a collection update.
     *
     * @param array<int|string|null> $oldPageIds
     * @param array<int|string|null> $newPageIds
     * @return int[]
     */
    public static function affectedPageIds(
        array $oldPageIds,
        array $newPageIds,
        ?string $oldCache,
        ?string $newCache
    ): array {
        $oldNorm = self::normalizeIds($oldPageIds);
        $newNorm = self::normalizeIds($newPageIds);

        if ($oldCache === $newCache && $oldNorm === $newNorm) {
            return [];
        }

        return self::normalizeIds(array_merge($oldNorm, $newNorm));
    }

    /**
     * Purge CDN cache URLs for the given page IDs.
     *
     * @param array<int|string|null> $pageIds
     */
    public static function purgePageIds(array $pageIds): void
    {
        $ids = self::normalizeIds($pageIds);
        if ($ids === []) {
            return;
        }

        $services = MediaWikiServices::getInstance();
        $pageStore = $services->getPageStore();
        $cacheUpdater = $services->getHTMLCacheUpdater();
        $flags = HTMLCacheUpdater::PURGE_INTENT_TXROUND_REFLECTED
            | HTMLCacheUpdater::PURGE_URLS_LINKSUPDATE_ONLY;

        foreach (array_chunk($ids, self::BATCH_SIZE) as $chunk) {
            $pages = [];
            $records = $pageStore->newSelectQueryBuilder()
                ->wherePageIds($chunk)
                ->caller(__METHOD__)
                ->fetchPageRecords();
            foreach ($records as $record) {
                $pages[] = $record;
            }
            if ($pages !== []) {
                $cacheUpdater->purgeTitleUrls($pages, $flags);
            }
        }
    }

    /**
     * @param array<int|string|null> $pageIds
     * @return int[]
     */
    private static function normalizeIds(array $pageIds): array
    {
        $seen = [];
        foreach ($pageIds as $pageId) {
            if ($pageId === null) {
                continue;
            }
            $id = (int) $pageId;
            if ($id > 0) {
                $seen[$id] = true;
            }
        }

        $ids = array_keys($seen);
        sort($ids, SORT_NUMERIC);

        return $ids;
    }
}
