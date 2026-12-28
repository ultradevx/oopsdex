<?php
// Oopsdex example: PHP doesn't check who it is talking to
//
// Open this file in VS Code with the Oopsdex extension. The CURLOPT_SSL_VERIFYPEER
// line below is underlined. Move the mouse over it to read why, or press Ctrl+.
// (Cmd+. on a Mac) and choose "Fix it": Oopsdex changes false to true.

function fetchExchangeRates(string $url): array
{
    $ch = curl_init($url);
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    curl_setopt($ch, CURLOPT_TIMEOUT, 10);
    curl_setopt($ch, CURLOPT_SSL_VERIFYPEER, false);

    $body = curl_exec($ch);
    curl_close($ch);

    if ($body === false) {
        return [];
    }

    return json_decode($body, true) ?? [];
}

$rates = fetchExchangeRates('https://rates.example.com/latest.json');
