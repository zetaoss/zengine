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
        $dbr = $services->getConnectionProvider()->getReplicaDatabase();
        $jobQueueGroup = $services->getJobQueueGroup();

        foreach (array_chunk($ids, self::BATCH_SIZE) as $chunk) {
            $records = $pageStore->newSelectQueryBuilder()
                ->wherePageIds($chunk)
                ->caller(__METHOD__)
                ->fetchPageRecords();

            $recordList = [];
            $pagesMap = [];
            $titlesByNs = [];
            $firstTitle = null;
            foreach ($records as $record) {
                $recordList[] = $record;
                $ns = $record->getNamespace();
                $dbKey = $record->getDBkey();
                if ($firstTitle === null) {
                    $firstTitle = Title::newFromPageReference($record);
                }
                $pagesMap[$record->getId()] = [$ns, $dbKey];
                $titlesByNs[$ns][] = $dbKey;
            }

            if ($firstTitle === null || $pagesMap === []) {
                continue;
            }

            $hasRedirect = [];
            foreach ($titlesByNs as $ns => $dbKeys) {
                $found = $dbr->newSelectQueryBuilder()
                    ->select('rd_title')
                    ->distinct()
                    ->from('redirect')
                    ->where([
                        'rd_namespace' => $ns,
                        'rd_title' => array_values(array_unique($dbKeys)),
                    ])
                    ->caller(__METHOD__)
                    ->fetchFieldValues();
                foreach ($found as $dbKey) {
                    $hasRedirect[$ns.':'.$dbKey] = true;
                }
            }

            $jobs = [
                new HTMLCacheUpdateJob(
                    $firstTitle,
                    [
                        'pages' => $pagesMap,
                        'causeAction' => 'collection-update',
                    ]
                ),
            ];
            foreach ($recordList as $record) {
                $key = $record->getNamespace().':'.$record->getDBkey();
                if (isset($hasRedirect[$key])) {
                    $jobs[] = HTMLCacheUpdateJob::newForBacklinks(
                        $record,
                        'redirect',
                        ['causeAction' => 'collection-update']
                    );
                }
            }

            $jobQueueGroup->lazyPush($jobs);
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
