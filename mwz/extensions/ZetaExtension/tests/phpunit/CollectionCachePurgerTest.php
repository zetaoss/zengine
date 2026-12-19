<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\TestCase;
use ZetaExtension\Collection\CollectionCachePurger;

final class CollectionCachePurgerTest extends TestCase
{
    public function test_returns_empty_when_cache_and_members_are_unchanged(): void
    {
        $cache = '{"id":1,"nodes":[{"id":10}]}';

        $this->assertSame(
            [],
            CollectionCachePurger::affectedPageIds([10, 20], [20, 10], $cache, $cache)
        );
    }

    public function test_returns_union_when_member_is_added(): void
    {
        $this->assertSame(
            [10, 20, 30],
            CollectionCachePurger::affectedPageIds([10, 20], [10, 20, 30], '{"v":1}', '{"v":2}')
        );
    }

    public function test_returns_union_including_removed_member(): void
    {
        $this->assertSame(
            [10, 20, 30],
            CollectionCachePurger::affectedPageIds([10, 20, 30], [10, 30], '{"v":1}', '{"v":2}')
        );
    }

    public function test_returns_all_members_when_cache_changes_without_id_changes(): void
    {
        $this->assertSame(
            [10, 20],
            CollectionCachePurger::affectedPageIds(
                [10, 20],
                [10, 20],
                '{"nodes":[{"id":10},{"id":20}]}',
                '{"nodes":[{"id":20},{"id":10}]}'
            )
        );
    }

    public function test_handles_new_and_deleted_collections(): void
    {
        $this->assertSame(
            [10, 20],
            CollectionCachePurger::affectedPageIds([], [20, 10], null, '{"v":1}')
        );
        $this->assertSame(
            [10, 20],
            CollectionCachePurger::affectedPageIds([20, 10], [], '{"v":1}', null)
        );
    }

    public function test_filters_invalid_and_duplicate_ids(): void
    {
        $this->assertSame(
            [10, 20],
            CollectionCachePurger::affectedPageIds(
                [null, 0, -5, '10', 10],
                [20, '20', 0, null],
                '{"v":1}',
                '{"v":2}'
            )
        );
    }
}
