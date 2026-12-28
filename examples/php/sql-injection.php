<?php
// Oopsdex example: A variable is put directly into an SQL query
//
// Open this file in VS Code with the Oopsdex extension. The line that builds
// $sql is underlined. Move the mouse over it to read why.

function findUserByName(PDO $pdo, string $name): ?array
{
    $sql = "SELECT * FROM users WHERE name = '$name'";

    $row = $pdo->query($sql)->fetch(PDO::FETCH_ASSOC);

    return $row ?: null;
}

$pdo = require __DIR__ . '/database.php';
$user = findUserByName($pdo, $_GET['name'] ?? '');

header('Content-Type: application/json');
echo json_encode($user);
