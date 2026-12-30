---
title: apt couldn't set up a package
match: 'Sub-process /usr/bin/dpkg returned an error code \(\d+\)'
example: 'E: Sub-process /usr/bin/dpkg returned an error code (1)'
links:
  - https://manpages.ubuntu.com/manpages/noble/man1/dpkg.1.html
  - https://manpages.ubuntu.com/manpages/noble/man8/apt-get.8.html
---

## Cause
This line only says that something failed. The real reason is some lines above, before
`dpkg: error processing package`. Often a service of the package can't start, the disk is
full, or two packages want the same file.

## Fix
1. Read the lines above, and solve what they say:
   - A service doesn't start, for example `nginx`: `journalctl -xeu nginx` shows why.
     Often another program already uses its port.
   - "No space left on device": `df -h` shows which disk is full.
   - "trying to overwrite ..., which is also in package": remove the other package first,
     if you don't need it.
2. Then finish the installation:
   ```sh
   sudo dpkg --configure -a
   sudo apt install -f
   ```
   Without step 1, this shows the same error again.
3. If you don't need the package, remove it: `sudo apt remove <package>`
   Be careful with `purge`: it also deletes the settings, and for a database maybe all
   its data.

Be careful with `--force-overwrite` and `--force-all`. They can break other programs.
