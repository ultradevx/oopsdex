<?php

// Oopsdex example: A PHP variable is put into a system command (Symfony)
//
// Open this file in VS Code with the Oopsdex extension. The shell_exec line
// below is underlined. Move the mouse over it to read why:
// a host like "example.com; rm -rf ~" makes the shell run a second command.

namespace App\Controller;

use Symfony\Component\HttpFoundation\Request;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\Routing\Attribute\Route;

class PingController
{
    #[Route('/ping')]
    public function ping(Request $request): Response
    {
        $host = $request->query->get('host');
        return new Response(shell_exec("ping -c 1 $host"));
    }
}
