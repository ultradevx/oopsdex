---
title: Protect the login
version: Linux with GNOME, like Ubuntu and Fedora
links:
  - https://help.gnome.org/system-admin-guide/login-automatic.html
---

## Why it matters
Without a password, everybody who sits down at your computer can read your files and use your accounts.

## Steps
1. **Open the settings.** Open Settings, click on System, and then on Users. In older versions, Users is directly in the list.
2. **Turn the automatic login off.** Click on Unlock and type your password. Then turn Automatic Login off.
3. **Set a password, if you have none.** Open the terminal and type this. It asks for the new password twice, and shows nothing while you type it.
   ```sh
   passwd
   ```
4. **Lock it when you go.** Press the Super key (it has the Windows logo on most keyboards) and L. It takes one second.
