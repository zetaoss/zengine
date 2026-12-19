<?php

namespace ZetaExtension\Collection;

use MediaWiki\JobQueue\Jobs\HTMLCacheUpdateJob;
use MediaWiki\MediaWikiServices;
use MediaWiki\Title\Title;

final class CollectionCachePurger
{
    private const BATCH_SIZE = 500;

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

    public static function purgePageIds(array $pageIds): void
    {
        $ids = self::normalizeIds($pageIds);
        if ($ids === []) {
            return;
        }

        $services = MediaWikiServices::getInstance();
        $pageStore = $services->getPageStore();
        $jobQueueGroup = $services->getJobQueueGroup();

        foreach (array_chunk($ids, self::BATCH_SIZE) as $chunk) {
            $records = $pageStore->newSelectQueryBuilder()
                ->wherePageIds($chunk)
                ->caller(__METHOD__)
                ->fetchPageRecords();

            $pagesMap = [];
            $firstTitle = null;
            $jobs = [];
            foreach ($records as $record) {
                $title = Title::newFromPageReference($record);
                if ($firstTitle === null) {
                    $firstTitle = $title;
                }
                $pagesMap[$record->getId()] = [$record->getNamespace(), $record->getDBkey()];
                $jobs[] = HTMLCacheUpdateJob::newForBacklinks(
                    $record,
                    'redirect',
                    ['causeAction' => 'collection-update']
                );
            }

            if ($firstTitle !== null && $pagesMap !== []) {
                array_unshift(
                    $jobs,
                    new HTMLCacheUpdateJob(
                        $firstTitle,
                        [
                            'pages' => $pagesMap,
                            'causeAction' => 'collection-update',
                        ]
                    )
                );
                $jobQueueGroup->lazyPush($jobs);
            }
        }
    }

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
