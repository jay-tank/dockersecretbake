<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Order;

class OrderController extends Controller
{
    public function destroy(Order $order)
    {
        $order->delete();

        return redirect('/orders');
    }
}
