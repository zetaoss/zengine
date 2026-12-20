<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Stat\RequestKind;

final class RequestKindTest extends TestCase
{
    public static function cases(): array
    {
        return [
            'api edit' => [true, 'api', 'POST', ['action' => 'edit']],
            'api edit by GET' => [false, 'api', 'GET', ['action' => 'edit']],
            'api rollback' => [false, 'api', 'POST', ['action' => 'rollback']],
            'api query' => [false, 'api', 'POST', ['action' => 'query']],
            'visual editor save' => [true, 'api', 'POST', ['action' => 'visualeditoredit', 'paction' => 'save']],
            'visual editor diff' => [false, 'api', 'POST', ['action' => 'visualeditoredit', 'paction' => 'diff']],
            'web save' => [true, 'index', 'POST', ['action' => 'submit']],
            'web preview' => [false, 'index', 'POST', ['action' => 'submit', 'wpPreview' => '1']],
            'web diff' => [false, 'index', 'POST', ['action' => 'submit', 'wpDiff' => '1']],
            'web edit form' => [false, 'index', 'GET', ['action' => 'edit']],
            'page view' => [false, 'index', 'GET', []],
            'rest create' => [true, 'rest', 'POST', [], '/w/rest.php/v1/page'],
            'rest update' => [true, 'rest', 'PUT', [], '/w/rest.php/v1/page/A%2FB'],
            'rest read' => [false, 'rest', 'GET', [], '/w/rest.php/v1/page/A'],
            'rest transform' => [false, 'rest', 'POST', [], '/w/rest.php/v1/transform/wikitext/to/html'],
            'load' => [false, 'load', 'GET', []],
        ];
    }

    #[DataProvider('cases')]
    public function testIsEdit(bool $expected, string $entryPoint, string $method, array $params, string $path = ''): void
    {
        $this->assertSame($expected, RequestKind::isEdit($entryPoint, $method, $params, $path));
    }
}
