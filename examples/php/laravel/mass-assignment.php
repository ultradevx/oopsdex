<?php
// Oopsdex example: Visitors may be able to set every field of a model
//
// Open this file in VS Code with the Oopsdex extension. The update line below is
// underlined. Move the mouse over it to read why. A visitor could send an extra
// field like is_admin=1, and it would be saved too.

namespace App\Http\Controllers;

use Illuminate\Http\Request;

class ProfileController extends Controller
{
    public function update(Request $request)
    {
        $request->validate([
            'name' => 'required|string|max:255',
            'email' => 'required|email',
        ]);

        $request->user()->update($request->all());

        return redirect()->route('profile.edit')->with('status', 'Profile saved.');
    }
}
