<?php

declare(strict_types=1);

namespace IdorGuard\Tests;

use IdorGuard\Finding;
use IdorGuard\Render;
use PHPUnit\Framework\TestCase;

final class RenderTest extends TestCase
{
    public function testTextWithNoFindings(): void
    {
        $this->assertSame("idorguard: 0 finding(s).\n", Render::text([]));
    }

    public function testTextWithFindings(): void
    {
        $findings = [
            new Finding('app/Http/Controllers/InvoiceController.php', 12, 'IDG001', 'no authorization check'),
        ];

        $output = Render::text($findings);

        $this->assertStringContainsString('InvoiceController.php:12: IDG001 no authorization check', $output);
        $this->assertStringContainsString('idorguard: 1 finding(s).', $output);
    }

    public function testJsonWithFindings(): void
    {
        $findings = [
            new Finding('a.php', 5, 'IDG001', 'msg'),
        ];

        $decoded = json_decode(Render::json($findings), true);

        $this->assertSame([
            ['file' => 'a.php', 'line' => 5, 'code' => 'IDG001', 'message' => 'msg'],
        ], $decoded);
    }

    public function testJsonWithNoFindings(): void
    {
        $this->assertSame('[]', trim(Render::json([])));
    }
}
