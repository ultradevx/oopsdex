<?php
// Oopsdex example: PHP saves an uploaded file under the name from the visitor
//
// Open this file in VS Code with the Oopsdex extension. The $target_file line
// below is underlined. Move the mouse over it to read why.

if ($_SERVER['REQUEST_METHOD'] !== 'POST') {
    http_response_code(405);
    exit;
}

$target_dir = __DIR__ . '/uploads/';
$target_file = $target_dir . basename($_FILES["fileToUpload"]["name"]);

if (move_uploaded_file($_FILES["fileToUpload"]["tmp_name"], $target_file)) {
    echo 'Thank you. Your file was uploaded.';
} else {
    http_response_code(500);
    echo 'Sorry, the upload did not work.';
}
