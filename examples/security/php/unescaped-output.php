<?php
// Oopsdex example: A PHP page prints a visitor's input without escaping it (XSS)
//
// Open this file in VS Code with the Oopsdex extension. The "Hello" line below is
// underlined. Move the mouse over it to read why.

session_start();

$title = 'Welcome';
?>
<!DOCTYPE html>
<html>
<head>
    <title><?= htmlspecialchars($title) ?></title>
</head>
<body>
    <h1><?= htmlspecialchars($title) ?></h1>
    <p>Hello <?php echo $_GET["name"]; ?></p>
    <a href="/logout.php">Log out</a>
</body>
</html>
