<?php

namespace ZetaExtension\YouTube;

use MediaWiki\Context\RequestContext;
use MediaWiki\MediaWikiServices;
use MediaWiki\Rest\HttpException;
use MediaWiki\Rest\SimpleHandler;
use Wikimedia\ParamValidator\ParamValidator;

class RestPlaylist extends SimpleHandler
{
    private const PAGE_SIZE = 50;
    private const MAX_ITEM_PAGES = 4;
    private const FAILED_LOOKUP_TTL = 300;
    private const STALE_TTL = 86400;
    private const MAX_REFRESHES_PER_MINUTE = 12;
    private const MAX_REFRESHES_PER_DAY = 100;
    private const MAX_API_REQUESTS_PER_DAY = 9000;
    private const EMPTY_PLAYLIST = ['title' => null, 'owner' => null, 'items' => []];
    private const BUSY_SENTINEL = '__busy__';

    public function getParamSettings()
    {
        return [
            'id' => [
                self::PARAM_SOURCE => 'path',
                ParamValidator::PARAM_TYPE => 'string',
                ParamValidator::PARAM_REQUIRED => true,
            ],
        ];
    }

    public function run($id)
    {
        if (!preg_match('/\A[A-Za-z0-9_-]{1,128}\z/', $id)) {
            throw new HttpException('Invalid YouTube playlist ID', 400);
        }

        $cache = MediaWikiServices::getInstance()->getMainWANObjectCache();
        $retryAfter = null;
        try {
            $result = $cache->getWithSetCallback(
                $cache->makeKey('zeta-youtube-playlist', 'v3', $id),
                3600,
                function ($oldValue, &$ttl) use ($id, &$retryAfter) {
                    $apiKey = getenv('YOUTUBE_API_KEY');
                    if (!$apiKey) {
                        throw new HttpException('YouTube playlist lookup is unavailable', 503);
                    }

                    try {
                        $store = $this->rateLimitStore();
                        $client = hash('sha256', (string) RequestContext::getMain()->getRequest()->getIP());
                        $now = time();
                        $this->enforceLimit(
                            $store->makeKey('youtube-playlist-refreshes', $client, (string) intdiv($now, 60)),
                            120,
                            self::MAX_REFRESHES_PER_MINUTE,
                            60 - ($now % 60),
                            $retryAfter
                        );
                        $this->enforceLimit(
                            $store->makeKey('youtube-playlist-refreshes-day', $client, $this->pacificDay()),
                            172800,
                            self::MAX_REFRESHES_PER_DAY
                        );

                        $metadata = $this->fetchPage('playlists', [
                            'id' => $id,
                            'part' => 'snippet',
                            'fields' => 'items(snippet(title,channelTitle))',
                        ], $apiKey)['items'][0]['snippet'] ?? null;

                        if ($metadata !== null) {
                            $items = $this->withVideoDetails($this->fetchItems($id, $apiKey), $apiKey, $ttl);
                            if ($items) {
                                return [
                                    'title' => $metadata['title'] ?? null,
                                    'owner' => $metadata['channelTitle'] ?? null,
                                    'items' => $items,
                                ];
                            }
                        }
                    } catch (HttpException $e) {
                        if (is_array($oldValue) && !empty($oldValue['items'])) {
                            $ttl = self::FAILED_LOOKUP_TTL;
                            return $oldValue;
                        }
                        if ($e->getCode() !== 502) {
                            throw $e;
                        }
                        $ttl = self::FAILED_LOOKUP_TTL;
                        return self::EMPTY_PLAYLIST;
                    }

                    $ttl = self::FAILED_LOOKUP_TTL;
                    return self::EMPTY_PLAYLIST;
                },
                ['lockTSE' => self::STALE_TTL, 'staleTTL' => self::STALE_TTL, 'busyValue' => self::BUSY_SENTINEL, 'hotTTR' => 0]
            );
        } catch (HttpException $e) {
            if ($e->getCode() === 429 && $retryAfter !== null) {
                $response = $this->getResponseFactory()->createJson(['message' => $e->getMessage()]);
                $response->setStatus(429);
                $response->setHeader('Retry-After', (string) $retryAfter);
                return $response;
            }
            throw $e;
        }

        if ($result === self::BUSY_SENTINEL) {
            $response = $this->getResponseFactory()->createJson(['message' => 'YouTube playlist lookup is in progress']);
            $response->setStatus(503);
            $response->setHeader('Retry-After', '2');
            return $response;
        }

        return $result;
    }

    private function pacificDay(): string
    {
        return (new \DateTimeImmutable('now', new \DateTimeZone('America/Los_Angeles')))->format('Y-m-d');
    }

    private function rateLimitStore()
    {
        return MediaWikiServices::getInstance()->getObjectCacheFactory()->getInstance('redis-persist');
    }

    private function enforceLimit(
        string $key,
        int $ttl,
        int $limit,
        ?int $retryAfterSeconds = null,
        ?int &$retryAfter = null
    ): void {
        $count = $this->rateLimitStore()->incrWithInit($key, $ttl, 1, 1);
        if ($count === false) {
            throw new HttpException('YouTube playlist rate limit is unavailable', 503);
        }
        if ($count > $limit) {
            if ($retryAfterSeconds !== null) {
                $retryAfter = max(1, $retryAfterSeconds);
            }
            throw new HttpException('YouTube playlist lookup limit reached', 429);
        }
    }

    private function fetchItems(string $id, string $apiKey): array
    {
        $query = [
            'playlistId' => $id,
            'part' => 'snippet,status',
            'maxResults' => self::PAGE_SIZE,
            'fields' => 'nextPageToken,items(snippet(title,videoOwnerChannelTitle,resourceId/videoId,thumbnails/medium/url),status/privacyStatus)',
        ];
        $items = [];

        for ($number = 0; $number < self::MAX_ITEM_PAGES; $number++) {
            $page = $this->fetchPage('playlistItems', $query, $apiKey);

            foreach ($page['items'] as $item) {
                $privacy = $item['status']['privacyStatus'] ?? null;
                if (!in_array($privacy, ['public', 'unlisted'], true)) {
                    continue;
                }
                $title = $item['snippet']['title'] ?? null;
                $videoId = $item['snippet']['resourceId']['videoId'] ?? null;
                if (is_string($title) && is_string($videoId) && preg_match('/\A[A-Za-z0-9_-]{11}\z/', $videoId)) {
                    $thumbnailUrl = $item['snippet']['thumbnails']['medium']['url'] ?? null;
                    $channelTitle = $item['snippet']['videoOwnerChannelTitle'] ?? null;
                    $items[] = [
                        'title' => $title,
                        'channelTitle' => is_string($channelTitle) ? $channelTitle : null,
                        'videoId' => $videoId,
                        'thumbnailUrl' => is_string($thumbnailUrl) ? $thumbnailUrl : null,
                    ];
                }
            }
            $query['pageToken'] = $page['nextPageToken'] ?? null;
            if (!$query['pageToken']) {
                break;
            }
        }

        return $items;
    }

    private function withVideoDetails(array $items, string $apiKey, int &$ttl): array
    {
        $details = [];
        $checked = [];
        foreach (array_chunk(array_unique(array_column($items, 'videoId')), self::PAGE_SIZE) as $ids) {
            try {
                $page = $this->fetchPage('videos', [
                    'id' => implode(',', $ids),
                    'part' => 'contentDetails,status',
                    'fields' => 'items(id,contentDetails/duration,status(embeddable,privacyStatus))',
                ], $apiKey);
            } catch (HttpException $e) {
                if ($e->getCode() !== 502) {
                    throw $e;
                }
                $ttl = self::FAILED_LOOKUP_TTL;
                break;
            }

            $checked += array_fill_keys($ids, true);
            foreach ($page['items'] as $video) {
                $id = $video['id'] ?? null;
                $status = $video['status'] ?? [];
                if (is_string($id) && ($status['embeddable'] ?? false)
                    && in_array($status['privacyStatus'] ?? null, ['public', 'unlisted'], true)) {
                    $details[$id] = self::durationSeconds($video['contentDetails']['duration'] ?? null);
                }
            }
        }

        $result = [];
        foreach ($items as $item) {
            $id = $item['videoId'];
            if (!isset($checked[$id]) || array_key_exists($id, $details)) {
                $result[] = $item + ['durationSeconds' => $details[$id] ?? null];
            }
        }

        return $result;
    }

    private static function durationSeconds($duration): ?int
    {
        if (!is_string($duration) || !preg_match('/\AP(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+)S)?)?\z/', $duration, $parts)) {
            return null;
        }

        $seconds = ((int) ($parts[1] ?? 0) * 24 + (int) ($parts[2] ?? 0)) * 3600
            + (int) ($parts[3] ?? 0) * 60 + (int) ($parts[4] ?? 0);
        return $seconds > 0 ? $seconds : null;
    }

    private function fetchPage(string $resource, array $query, string $apiKey): array
    {
        $services = MediaWikiServices::getInstance();
        $this->enforceLimit(
            $this->rateLimitStore()->makeKey('youtube-playlist-api-requests', $this->pacificDay()),
            172800,
            self::MAX_API_REQUESTS_PER_DAY
        );
        $http = $services->getHttpRequestFactory();
        $request = $http->create(
            'https://www.googleapis.com/youtube/v3/' . $resource . '?' . http_build_query($query),
            ['timeout' => 3, 'connectTimeout' => 2],
            __METHOD__
        );
        $request->setHeader('X-Goog-Api-Key', $apiKey);
        if (!$request->execute()->isOK()) {
            throw new HttpException('Could not load the YouTube playlist', 502);
        }

        $page = json_decode($request->getContent(), true);
        if (!isset($page['items']) || !is_array($page['items'])) {
            throw new HttpException('Invalid YouTube playlist response', 502);
        }

        return $page;
    }
}
