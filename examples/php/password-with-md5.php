<?php
// Oopsdex example: PHP saves passwords with md5 or sha1
//
// Open this file in VS Code with the Oopsdex extension. The md5 line below is
// underlined. Move the mouse over it to read why.

function registerUser(PDO $pdo, string $email, string $password): int
{
    $hash = md5($password);

    $statement = $pdo->prepare('INSERT INTO users (email, password_hash) VALUES (?, ?)');
    $statement->execute([$email, $hash]);

    return (int) $pdo->lastInsertId();
}

$pdo = require __DIR__ . '/database.php';
$id = registerUser($pdo, $_POST['email'] ?? '', $_POST['new_password'] ?? '');

header('Location: /welcome.php');
