<?php
// Oopsdex example: The visitor chooses which PHP file is loaded
//
// Open this file in VS Code with the Oopsdex extension. The include line in the
// <main> part below is underlined. Move the mouse over it to read why.

require __DIR__ . '/bootstrap.php';

$title = 'My Shop';
?>
<!DOCTYPE html>
<html>
<head>
    <title><?= htmlspecialchars($title) ?></title>
</head>
<body>
    <?php include __DIR__ . '/partials/menu.php'; ?>

    <main>
        <?php include $_GET['page'] . '.php'; ?>
    </main>
</body>
</html>
