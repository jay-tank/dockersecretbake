<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Invoice;

class InvoiceController extends Controller
{
    /**
     * Route: GET /invoices/{invoice}
     *
     * $this->authorize(...) resolves and runs InvoicePolicy::view($user,
     * $invoice) before the model is ever returned to the caller.
     */
    public function show(Invoice $invoice)
    {
        $this->authorize('view', $invoice);

        return view('invoices.show', ['invoice' => $invoice]);
    }
}
