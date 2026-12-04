<?php

namespace ZetaExtension\Description;

use DOMDocument;
use DOMElement;
use DOMNode;
use DOMText;

final class DescriptionExtractor
{
    private const MAX_CHARS = 150;

    private const MIN_CHARS = 20;

    private const MAX_SECTIONS = 3;

    private const MAX_SECTION_BYTES = 16384;

    private const SEPARATOR = ' · ';

    private const HEADING = '<div class="mw-heading';

    private const END_SECTION = '/^<div class="mw-heading[^>]*><h2 id="(같이_보기|참고|참고_자료|각주|외부_링크)"/u';

    private const SKIP_TAGS = ['table', 'style', 'script', 'figure', 'pre', 'math', 'noscript', 'iframe', 'svg'];

    private const SKIP_CLASSES = ['mw-heading', 'mw-editsection', 'reference', 'references', 'noprint', 'noexcerpt', 'error', 'toc', 'gallery', 'thumb'];

    private const BLOCK_TAGS = ['p', 'div', 'ul', 'ol', 'li', 'dl', 'dt', 'dd', 'blockquote', 'br', 'hr'];

    public static function extract(string $html, string $title = ''): string
    {
        $lines = [];
        foreach (self::sections($html) as $section) {
            if (preg_match(self::END_SECTION, $section)) {
                break;
            }
            array_push($lines, ...self::sectionLines($section));
            if (mb_strlen(implode(self::SEPARATOR, $lines)) >= self::MIN_CHARS) {
                break;
            }
        }

        $text = implode(self::SEPARATOR, $lines);

        return self::normalize($text) === self::normalize($title) ? '' : self::truncate($text);
    }

    private static function sections(string $html): iterable
    {
        $start = 0;
        for ($i = 0; $i <= self::MAX_SECTIONS; $i++) {
            $next = strpos($html, self::HEADING, $start + ($i > 0 ? 1 : 0));
            $length = ($next === false ? strlen($html) : $next) - $start;
            yield mb_strcut($html, $start, min($length, self::MAX_SECTION_BYTES), 'UTF-8');
            if ($next === false) {
                return;
            }
            $start = $next;
        }
    }

    private static function sectionLines(string $html): array
    {
        if (trim(strip_tags($html)) === '') {
            return [];
        }

        $doc = new DOMDocument;
        $previous = libxml_use_internal_errors(true);
        $doc->loadHTML('<?xml encoding="UTF-8"><body>'.$html.'</body>', LIBXML_NONET);
        libxml_clear_errors();
        libxml_use_internal_errors($previous);

        $body = $doc->getElementsByTagName('body')->item(0);
        if (! $body) {
            return [];
        }

        $text = '';
        self::appendText($body, $text);
        $text = preg_replace(['/<img\b[^>]*>/i', '/\[\d+\]/', '/\{\{\s*#.*/'], '', $text);

        $lines = [];
        foreach (explode("\n", $text) as $line) {
            $line = trim(preg_replace('/\s+/u', ' ', $line));
            if (preg_match('/[\p{L}\p{N}]/u', $line)) {
                $lines[] = $line;
            }
        }

        return $lines;
    }

    private static function normalize(string $text): string
    {
        return mb_strtolower(preg_replace('/[\s_]+/u', '', $text));
    }

    private static function appendText(DOMNode $node, string &$text): void
    {
        foreach ($node->childNodes as $child) {
            if ($child instanceof DOMText) {
                $text .= str_replace(["\n", "\r"], ' ', $child->data);

                continue;
            }
            if (! $child instanceof DOMElement || self::isSkipped($child)) {
                continue;
            }

            $isBlock = in_array($child->tagName, self::BLOCK_TAGS, true);
            $text .= $isBlock ? "\n" : '';
            self::appendText($child, $text);
            $text .= $isBlock ? "\n" : '';
        }
    }

    private static function isSkipped(DOMElement $element): bool
    {
        if (in_array($element->tagName, self::SKIP_TAGS, true)) {
            return true;
        }
        $classes = preg_split('/\s+/', $element->getAttribute('class'), -1, PREG_SPLIT_NO_EMPTY);

        return array_intersect($classes, self::SKIP_CLASSES) !== [];
    }

    private static function truncate(string $text): string
    {
        if (mb_strlen($text) <= self::MAX_CHARS) {
            return $text;
        }

        $cut = mb_substr($text, 0, self::MAX_CHARS);
        $space = mb_strrpos($cut, ' ');
        if ($space !== false && $space > self::MAX_CHARS / 2) {
            $cut = mb_substr($cut, 0, $space);
        }

        return preg_replace('/[ ·,]+$/u', '', $cut).'…';
    }
}
