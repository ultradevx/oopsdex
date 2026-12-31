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
1. **See which one you have.** Most kinds of Linux use ufw or firewalld. This shows which one is there, and whether it runs:
   ```sh
   systemctl status ufw firewalld
   ```
2. **Install one, if there is none.** Take only one of them. ufw is the simpler one. Look for it in the software center of your Linux.
3. **Is this computer far away?** If you use it over SSH, allow SSH before you turn the firewall on. Otherwise it locks you out. This is for ufw:
   ```sh
   sudo ufw allow 22/tcp
   ```
4. **Turn it on.** This is for ufw. The page of firewalld says how to turn that one on.
   ```sh
   sudo ufw enable
   ```
   [firewalld: turn it on](https://firewalld.org/documentation/howto/enable-and-disable-firewalld.html)
