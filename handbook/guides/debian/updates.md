---
title: Install the updates, and let them come by themselves
version: Debian, Ubuntu and Mint
links:
  - https://documentation.ubuntu.com/security/security-updates/
  - https://wiki.debian.org/PeriodicUpdates
---

## Why it matters
Updates close holes that attackers use to get in. Many attacks use holes that have had an update for months.

## Steps
1. **Install what is there.** Open the terminal, type this, and press Enter. It asks for your password, and shows nothing while you type it.
   ```sh
   sudo apt update && sudo apt upgrade
   ```
2. **Install the helper.** It installs security updates every day, without asking.
   ```sh
   sudo apt install unattended-upgrades
   ```
3. **Turn it on.** Answer the question with Yes.
   ```sh
   sudo dpkg-reconfigure unattended-upgrades
   ```
   [Ubuntu: security updates](https://documentation.ubuntu.com/security/security-updates/)
4. **Restart when it asks.** Some updates, like the ones for the core of Linux, only work after a restart.
