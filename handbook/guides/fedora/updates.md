---
title: Install the updates, and let them come by themselves
version: Fedora
links:
  - https://docs.fedoraproject.org/en-US/quick-docs/autoupdates/
---

## Why it matters
Updates close holes that attackers use to get in. Many attacks use holes that have had an update for months.

## Steps
1. **Install what is there.** Open the terminal, type this, and press Enter. It asks for your password, and shows nothing while you type it. Restart afterwards.
   ```sh
   sudo dnf upgrade --refresh
   ```
2. **Install the helper.** It can install updates every day, without asking.
   ```sh
   sudo dnf install dnf5-plugin-automatic
   ```
3. **Tell it to install.** Without this, it only downloads them. Open its settings with the command below, and write these two lines in the file: [commands] and, below it, apply_updates=True. Then press Ctrl and O, Enter, and Ctrl and X.
   ```sh
   sudo nano /etc/dnf/automatic.conf
   ```
4. **Turn it on.** It then looks for updates every day.
   ```sh
   sudo systemctl enable --now dnf5-automatic.timer
   ```
   [Fedora: automatic updates](https://docs.fedoraproject.org/en-US/quick-docs/autoupdates/)
