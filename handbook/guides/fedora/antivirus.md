---
title: Install a program that finds malware
version: Fedora
links:
  - https://docs.clamav.net/manual/Installing/Packages.html
---

## Why it matters
Linux has no antivirus program of its own. ClamAV is free and finds known malware, but only when you ask it to look.

## Steps
1. **Install ClamAV.** Open the terminal, type this, and press Enter. It asks for your password, and shows nothing while you type it.
   ```sh
   sudo dnf install clamav clamav-update
   ```
2. **Get its list.** This gets the list of known malware. The first time takes a few minutes.
   ```sh
   sudo freshclam
   ```
3. **Look at your downloads.** This only looks. It changes nothing. It can take a while.
   ```sh
   clamscan --infected --recursive ~/Downloads
   ```
4. **Ask Oopsdex about one file.** Oopsdex can now ask ClamAV about a file, before you open it.
   ```sh
   oopsdex guard --file ~/Downloads/file-that-you-got
   ```
