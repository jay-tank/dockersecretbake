<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Invoice;

class InvoiceController extends Controller
{
    /**
     * Route: GET /invoices/{invoice}
     *
     * Laravel implicitly resolves $invoice from the route's {invoice}
     * segment (route-model binding) -- but nothing here checks that the
     * currently authenticated user is allowed to view THIS invoice. Any
     * logged-in user can view any other user's invoice by guessing/
     * incrementing the URL.
     */
    public function show(Invoice $invoice)
    {
        return view('invoices.show', ['invoice' => $invoice]);
    }
}
