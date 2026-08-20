<?php

declare(strict_types=1);

namespace SessionLock\Tests;

use PHPUnit\Framework\TestCase;
use SessionLock\Finding;
use SessionLock\Render;

final class RenderTest extends TestCase
{
    public function testTextRenderWithNoFindings(): void
    {
        $output = Render::text([]);

        $this->assertSame("sessionlock: 0 finding(s).\n", $output);
    }

    public function testTextRenderWithFindings(): void
    {
        $finding = new Finding('example.php', 5, 'SL001', 'session held across long op');

        $output = Render::text([$finding]);

        $this->assertStringContainsString('example.php:5: SL001 session held across long op', $output);
        $this->assertStringContainsString('sessionlock: 1 finding(s).', $output);
    }

    public function testJsonRenderWithNoFindings(): void
    {
        $output = Render::json([]);

        $this->assertSame([], json_decode($output, true));
    }

    public function testJsonRenderWithFindings(): void
    {
        $finding = new Finding('example.php', 5, 'SL001', 'session held across long op');

        $output = Render::json([$finding]);
        $decoded = json_decode($output, true);

        $this->assertCount(1, $decoded);
        $this->assertSame('example.php', $decoded[0]['file']);
        $this->assertSame(5, $decoded[0]['line']);
        $this->assertSame('SL001', $decoded[0]['code']);
    }
}
