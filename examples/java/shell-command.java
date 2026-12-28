// Oopsdex example: A Java variable is put into a system command
//
// Open this file in VS Code with the Oopsdex extension. The ProcessBuilder line
// below is underlined. Move the mouse over it to read why: a host like
// "example.com; rm -rf ~" makes the shell run a second command.

package com.example.tools;

import java.io.IOException;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class PingController {

    @GetMapping("/ping")
    public String ping(@RequestParam String host) throws IOException, InterruptedException {
        Process process = new ProcessBuilder("sh", "-c", "ping -c 1 " + host).start();
        int exitCode = process.waitFor();
        return exitCode == 0 ? "up" : "down";
    }
}
