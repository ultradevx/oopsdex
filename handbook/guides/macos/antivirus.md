---
title: Get the newest malware list of Apple
version: macOS 26
opens: 'x-apple.systempreferences:com.apple.Software-Update-Settings.extension'
links:
  - https://support.apple.com/guide/security/sup95904c270/web
  - https://support.apple.com/en-us/101591
---

## Why it matters
Your Mac has a protection from Apple, called XProtect. It stops malware that Apple knows, but only with a new list.

## Steps
1. **Open the settings.** Click on the Apple menu, then on System Settings, on General, and on Software Update.
2. **Turn the lists on.** Next to Automatic Updates, click on the info button (i). Turn on Install system data files and security updates. On an older Mac, its name is Install Security Responses and system files.
3. **Get the list now.** You don't have to wait. Open the Terminal, type this, and press Enter. It asks for your password, and shows nothing while you type it.
   ```sh
   sudo xprotect update
   ```
4. **Update macOS too.** If Software Update shows an update, install it. Very old versions of macOS don't get everything any more.
   [Apple: updates in the background](https://support.apple.com/en-us/101591)
