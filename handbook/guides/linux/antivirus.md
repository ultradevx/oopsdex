---
title: Install a program that finds malware
version: Linux
links:
  - https://docs.clamav.net/manual/Installing/Packages.html
---

## Why it matters
Linux has no antivirus program of its own. ClamAV is free and finds known malware, but only when you ask it to look.

## Steps
1. **Install ClamAV.** Look for the package clamav in the software center of your Linux. The page of ClamAV has the command for each kind of Linux.
   [ClamAV: install it](https://docs.clamav.net/manual/Installing/Packages.html)
2. **Get its list.** This gets the list of known malware. The first time takes a few minutes.
   ```sh
   sudo freshclam
   ```
3. **Keep the list new.** There is new malware every day. If your Linux has this service, it gets the new list by itself from now on. If the answer says that there is no such service, do step 2 again every few days.
   ```sh
   sudo systemctl enable --now clamav-freshclam
   ```
4. **Scan once more.** Now ClamAV can look at your files. In the app, click on Scan now. In the terminal, type this:
   ```sh
   oopsdex guard --scan
   ```
