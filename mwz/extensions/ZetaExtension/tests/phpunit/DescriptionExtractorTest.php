<?php

namespace ZetaExtension\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;
use ZetaExtension\Description\DescriptionExtractor;

final class DescriptionExtractorTest extends TestCase
{
    private static function heading(string $id): string
    {
        return '<div class="mw-heading mw-heading2"><h2 id="'.$id.'">'.$id.'</h2></div>';
    }

    public static function cases(): array
    {
        $overview = self::heading('개요');

        return [
            'empty' => ['', '', ''],
            'list' => [
                $overview.'<dl><dt>cp (copy)</dt><dt>/bin/cp</dt></dl><ul><li>리눅스 파일 복사 명령어</li></ul>'.self::heading('옵션').'<p>옵션 설명</p>',
                '리눅스 cp',
                'cp (copy) · /bin/cp · 리눅스 파일 복사 명령어',
            ],
            'lead text before the first heading' => ['<p>제목 앞에 나오는 충분히 긴 첫 문단 글이다.</p>'.$overview.'<p>다음</p>', '', '제목 앞에 나오는 충분히 긴 첫 문단 글이다.'],
            'nested table' => ['<table><tr><td><table><tr><td>안</td></tr></table>표</td></tr></table><p>밖의 본문 문장이 남는다 &amp; &lt;b&gt;</p>', '', '밖의 본문 문장이 남는다 & <b>'],
            'noise' => ['<p>앞글<sup class="reference">[1]</sup> <a>[3]</a> &lt;img src="x"&gt;뒤에 오는 글</p><p>{{#vardefine:i|2}}</p><p>}}</p>', '', '앞글 뒤에 오는 글'],
            'short section continues' => [$overview.'<p>짧은 글</p>'.self::heading('가사').'<p>이어지는 절의 내용</p>', '', '짧은 글 · 이어지는 절의 내용'],
            'stops at see also' => [$overview.'<p>짧은 글</p>'.self::heading('같이_보기').'<p>다른 문서</p>', '', '짧은 글'],
            'same as title' => [$overview.'<p>C++ make_pair()</p><pre>code</pre>', 'C++ make pair()', ''],
        ];
    }

    #[DataProvider('cases')]
    public function test_extract(string $html, string $title, string $want): void
    {
        $this->assertSame($want, DescriptionExtractor::extract($html, $title));
    }

    public function test_truncates_at_a_space(): void
    {
        $got = DescriptionExtractor::extract('<p>'.str_repeat('가나다 ', 100).'</p>');
        $this->assertLessThanOrEqual(151, mb_strlen($got));
        $this->assertStringEndsWith('가나다…', $got);
    }

    public function test_section_cut_keeps_valid_utf8(): void
    {
        $got = DescriptionExtractor::extract('<p>'.str_repeat('가', 20000).'</p>');
        $this->assertTrue(mb_check_encoding($got, 'UTF-8'));
        $this->assertSame(151, mb_strlen($got));
    }

    public function test_truncation_keeps_multibyte_last_character(): void
    {
        $got = DescriptionExtractor::extract('<p>'.str_repeat('닷', 160).'</p>');
        $this->assertSame(str_repeat('닷', 150).'…', $got);
    }
}
