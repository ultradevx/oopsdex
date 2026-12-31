<?php
// Oopsdex example: A variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The DB::select line is
// underlined. Move the mouse over it to read why.

use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Route;

Route::get('/users', function (Request $request) {
    $name = $request->input('name');

    $users = DB::select("SELECT * FROM users WHERE name = '$name'");

    return response()->json($users);
});
