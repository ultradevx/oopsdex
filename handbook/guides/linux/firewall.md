---
title: Turn a firewall on
version: Linux
links:
  - https://firewalld.org/documentation/howto/enable-and-disable-firewalld.html
  - https://wiki.debian.org/Uncomplicated%20Firewall%20%28ufw%29
---

## Why it matters
The firewall stops other computers from reaching into yours, for example in the Wi-Fi of a hotel or a café.

## Steps
1. **See which one you have.** Most kinds of Linux use ufw or firewalld. This only shows which of them is installed. If you see firewalld, follow its page, and don't install ufw too.
   ```sh
   command -v ufw firewall-cmd
   ```
   [firewalld: turn it on](https://firewalld.org/documentation/howto/enable-and-disable-firewalld.html)
2. **Install one, if there is none.** Take only one of them. ufw is the simpler one. Look for it in the software center of your Linux. The next steps are for ufw.
3. **Is this computer far away?** If you use it over SSH, allow SSH first. Otherwise the firewall locks you out. If your SSH uses another number than 22, type that one. Go on only when the answer says "Rules updated".
   ```sh
   sudo ufw allow 22/tcp
   ```
4. **Turn it on.** In some kinds of Linux, the firewall is off again after a restart if only one of these two lines ran. So type both.
   ```sh
   sudo ufw enable
   sudo systemctl enable --now ufw
   ```
5. **Look if it is on.** The answer must start with "Status: active". Look once more after the next restart.
   ```sh
   sudo ufw status
   ```
