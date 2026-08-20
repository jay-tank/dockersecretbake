<?php

declare(strict_types=1);

namespace IdorGuard\Tests;

use IdorGuard\Scanner;
use PHPUnit\Framework\TestCase;

final class ScannerTest extends TestCase
{
    public function testFlagsRouteModelBoundParamWithNoAuthorizationCheck(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(Invoice $invoice)
    {
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
        $this->assertSame('IDG001', $findings[0]->code);
        $this->assertStringContainsString('invoice', $findings[0]->message);
    }

    public function testDoesNotFlagWhenThisAuthorizeIsPresent(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(Invoice $invoice)
    {
        $this->authorize('view', $invoice);
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagWhenGateFacadeIsUsed(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
use Illuminate\Support\Facades\Gate;
class InvoiceController extends Controller
{
    public function show(Invoice $invoice)
    {
        Gate::authorize('view', $invoice);
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagWhenCanMethodIsUsed(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(Invoice $invoice)
    {
        if (! auth()->user()->can('view', $invoice)) {
            abort(403);
        }
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagWhenAbortUnlessIsUsed(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(Invoice $invoice)
    {
        abort_unless($invoice->user_id === auth()->id(), 403);
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    // --- False-positive avoidance ---

    public function testDoesNotFlagNonControllerClasses(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Services;
use App\Models\Invoice;
class InvoiceExporter
{
    public function export(Invoice $invoice)
    {
        return $invoice->toArray();
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagFormRequestTypedParams(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Http\Requests\StoreInvoiceRequest;
class InvoiceController extends Controller
{
    public function store(StoreInvoiceRequest $request)
    {
        return response()->json($request->validated());
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagMethodsWithNoClassTypedParam(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
class InvoiceController extends Controller
{
    public function show(int $id)
    {
        return response()->json(['id' => $id]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagNonPublicMethods(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    private function render(Invoice $invoice)
    {
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagConstructorInjection(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function __construct(private Invoice $template)
    {
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testDoesNotFlagNullableModelParamWhenAuthorized(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(?Invoice $invoice = null)
    {
        $this->authorize('view', $invoice);
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $this->assertSame([], Scanner::scanSource($source, 'test.php'));
    }

    public function testFlagsNullableModelParamWhenUnauthorized(): void
    {
        $source = <<<'PHP'
<?php
namespace App\Http\Controllers;
use App\Models\Invoice;
class InvoiceController extends Controller
{
    public function show(?Invoice $invoice = null)
    {
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');
        $this->assertCount(1, $findings);
        $this->assertSame('IDG001', $findings[0]->code);
    }

    public function testHandlesUnparsableSourceGracefully(): void
    {
        $this->assertSame([], Scanner::scanSource('<?php this is not valid php {{{', 'broken.php'));
    }

    public function testScanPathReturnsEmptyForMissingPath(): void
    {
        $this->assertSame([], Scanner::scanPath('/no/such/path/anywhere'));
    }

    public function testScanPathScansDirectoryRecursively(): void
    {
        $findings = Scanner::scanPath(__DIR__ . '/fixtures');

        $this->assertNotEmpty($findings);
        foreach ($findings as $finding) {
            $this->assertSame('IDG001', $finding->code);
        }
    }
}
