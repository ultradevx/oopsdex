<?php

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class OrderController extends Controller
{
    public function show(Request $request)
    {
        $orders = DB::select("SELECT * FROM orders WHERE id = " . $request->id);

        return view('orders.show', ['orders' => $orders]);
    }
}
