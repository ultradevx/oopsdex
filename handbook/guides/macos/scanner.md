---
title: Install a program that can scan your files
version: macOS 26
links:
  - https://docs.clamav.net/manual/Installing/Packages.html
---

## Why it matters
Your Mac stops malware that Apple knows when it starts, but nobody can ask it about a file before. ClamAV is free, and Oopsdex can ask it.

## Steps
1. **Get Homebrew.** It installs programs like ClamAV. Open its page, copy the command there, paste it into the Terminal, and press Enter. If you have it already, go on with the next step.
   [Homebrew](https://brew.sh/)
2. **Install ClamAV.** Type this into the Terminal, and press Enter.
   ```sh
   brew install clamav
   ```
3. **Make its settings.** ClamAV brings an example. This copies it, and turns off the line that says that it is only an example.
   ```sh
   sed 's/^Example/#Example/' "$(brew --prefix)/etc/clamav/freshclam.conf.sample" > "$(brew --prefix)/etc/clamav/freshclam.conf"
   ```
   [ClamAV: with Homebrew](https://docs.clamav.net/manual/Installing/Packages.html)
4. **Get its list.** This gets the list of known malware. The first time takes a few minutes. Do it again every few days, because there is new malware every day.
   ```sh
   freshclam
   ```
5. **Scan once more.** Now ClamAV can look at your files. In the app, click on Scan now. In the terminal, type this:
   ```sh
   oopsdex guard --scan
   ```
