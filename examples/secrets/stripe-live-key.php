<?php
// Oopsdex example: A secret Stripe key is in the code
//
// Open this file in VS Code with the Oopsdex extension. The StripeClient line
// below is underlined. Move the mouse over it to read why.

require __DIR__ . '/vendor/autoload.php';

$stripe = new \Stripe\StripeClient('sk_live_0123456789abcd');

$session = $stripe->checkout->sessions->create([
    'mode' => 'payment',
    'line_items' => [[
        'price' => 'price_1Shirt',
        'quantity' => 1,
    ]],
    'success_url' => 'https://shop.example.org/thanks',
    'cancel_url' => 'https://shop.example.org/cart',
]);

header('Location: ' . $session->url);
