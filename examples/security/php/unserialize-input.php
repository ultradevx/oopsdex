<?php
// Oopsdex example: PHP turns input from a visitor into objects
//
// Open this file in VS Code with the Oopsdex extension. The unserialize line
// below is underlined. Move the mouse over it to read why.

$cart = [];

if (isset($_COOKIE['cart'])) {
    $cart = unserialize($_COOKIE['cart']);
}

$total = 0;
foreach ($cart as $item) {
    $total += $item['price'] * $item['quantity'];
}
?>
<!DOCTYPE html>
<html>
<body>
    <h1>Your cart</h1>
    <p><?= count($cart) ?> items, total <?= number_format($total, 2) ?> EUR</p>
</body>
</html>
