---
title: Let your Mac check new apps
version: macOS 26
opens: 'x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension'
links:
  - https://support.apple.com/en-us/102445
---

## Why it matters
Gatekeeper is the part of macOS that checks who made an app before it runs for the first time. Without it, every app from the internet can start.

## Steps
1. **Open the settings.** Click on the Apple menu, then on System Settings, and on Privacy & Security. Go down to Security.
2. **Choose who may make apps.** Below Allow applications from, choose App Store & Known Developers. If you only use the App Store, choose App Store.
3. **Look if it worked.** Open the Terminal, type this, and press Enter. The answer must be "assessments enabled". If it isn't, choose App Store first, and then your choice again.
   ```sh
   spctl --status
   ```
4. **Don't let a website talk you out of it.** Some websites ask you to open an app with a right click, or to paste a command in the Terminal. That is how a lot of malware gets on a Mac.
   [Apple: open apps safely](https://support.apple.com/en-us/102445)
