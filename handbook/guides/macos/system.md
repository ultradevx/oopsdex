---
title: Turn the protection of the system on
version: macOS 26
links:
  - https://developer.apple.com/documentation/security/disabling-and-enabling-system-integrity-protection
  - https://support.apple.com/en-us/102518
---

## Why it matters
System Integrity Protection stops programs from changing macOS itself, even with your password. It is on in every new Mac. If it is off, somebody turned it off.

## Steps
1. **Shut your Mac down.** Click on the Apple menu, and then on Shut Down. The next steps are only possible before macOS starts, so read them on another device.
2. **Start it in Recovery.** On a Mac with an Apple chip, hold the power button until you see Options. Click on it, and then on Continue. On a Mac with an Intel chip, press the power button, and hold Command and R at once.
   [Apple: start in Recovery](https://support.apple.com/en-us/102518)
3. **Open the Terminal.** In the menu at the top, click on Utilities, and then on Terminal.
4. **Turn it on.** Type this, and press Enter.
   ```sh
   csrutil enable
   ```
5. **Restart.** Click on the Apple menu, and then on Restart. Then let Oopsdex look again.
