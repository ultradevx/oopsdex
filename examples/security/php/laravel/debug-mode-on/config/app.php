<?php
// Oopsdex example: Laravel's debug mode is switched on in the code
//
// Open this file in VS Code with the Oopsdex extension. The 'debug' line below is
// underlined. Move the mouse over it to read why, or press Ctrl+. (Cmd+. on a Mac)
// and choose "Fix it": Oopsdex changes the default from true to false.

return [

    'name' => env('APP_NAME', 'Laravel'),

    'env' => env('APP_ENV', 'production'),

    'debug' => env('APP_DEBUG', true),

    'url' => env('APP_URL', 'http://localhost'),

    'timezone' => 'UTC',

    'locale' => 'en',

    'cipher' => 'AES-256-CBC',

    'key' => env('APP_KEY'),

];
