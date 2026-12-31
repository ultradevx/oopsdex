---
title: Turn the firewall on
version: Debian, Ubuntu and Mint
links:
  - https://ubuntu.com/server/docs/how-to/security/firewalls/
  - https://wiki.debian.org/Uncomplicated%20Firewall%20%28ufw%29
---

## Why it matters
The firewall stops other computers from reaching into yours, for example in the Wi-Fi of a hotel or a café. In Ubuntu, it is there, but turned off.

## Steps
1. **Install it, if it isn't there.** Ubuntu and Mint have it already. This does no harm if it is there:
   ```sh
   sudo apt install ufw
   ```
2. **Is this computer far away?** If you use it over SSH, allow SSH first. Otherwise the firewall locks you out. If your SSH uses another number than 22, type that one. Go on only when the answer says "Rules updated". If the computer is in front of you, go on with the next step.
   ```sh
   sudo ufw allow 22/tcp
   ```
3. **Turn it on.** It stays on after a restart.
   ```sh
   sudo ufw enable
   ```
4. **Look if it is on.** The answer must start with "Status: active".
   ```sh
   sudo ufw status
   ```
   [Ubuntu: firewall](https://ubuntu.com/server/docs/how-to/security/firewalls/)
