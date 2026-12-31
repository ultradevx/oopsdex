---
title: Turn the firewall on
version: Fedora
links:
  - https://docs.fedoraproject.org/en-US/quick-docs/firewalld/
  - https://firewalld.org/documentation/howto/enable-and-disable-firewalld.html
---

## Why it matters
The firewall stops other computers from reaching into yours, for example in the Wi-Fi of a hotel or a café. In Fedora, it is normally on.

## Steps
1. **Turn it on.** Open the terminal, type this, and press Enter. It stays on after a restart. SSH stays allowed.
   ```sh
   sudo systemctl unmask firewalld
   sudo systemctl enable --now firewalld
   ```
2. **Look if it is on.** The answer must be "running".
   ```sh
   sudo firewall-cmd --state
   ```
   [Fedora: firewalld](https://docs.fedoraproject.org/en-US/quick-docs/firewalld/)
3. **Something doesn't work any more?** Then the firewall may stop it. Allow only this one thing, and don't turn the firewall off. The page of Fedora says how.
