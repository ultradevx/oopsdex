<?php
// Oopsdex example: PHP sends people to an address from the request
//
// Open this file in VS Code with the Oopsdex extension. The last redirect line
// in login() is underlined. Move the mouse over it to read why.

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;

class LoginController extends Controller
{
    public function login(Request $request)
    {
        $credentials = $request->validate([
            'email' => 'required|email',
            'password' => 'required',
        ]);

        if (! Auth::attempt($credentials)) {
            return back()->withErrors(['email' => 'Wrong email or password.']);
        }

        $request->session()->regenerate();

        return redirect($request->input('next'));
    }
}
