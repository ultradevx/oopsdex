<?php
// Oopsdex example: A PHP variable is put into a system command
//
// Open this file in VS Code with the Oopsdex extension. The exec line below is
// underlined. Move the mouse over it to read why.

$host = $_GET['host'] ?? 'localhost';

exec('ping -c 3 ' . $host, $lines);
?>
<!DOCTYPE html>
<html>
<body>
    <h1>Ping result</h1>
    <pre><?php foreach ($lines as $line) {
        echo htmlspecialchars($line), "\n";
    } ?></pre>
</body>
</html>
