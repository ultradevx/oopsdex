---
title: An installation with dpkg stopped in the middle
match: 'dpkg was interrupted, you must manually run .(sudo )?dpkg --configure -a'
example:
  - 'E: dpkg was interrupted, you must manually run ''sudo dpkg --configure -a'' to correct the problem.'
  - 'E: dpkg was interrupted, you must manually run ''dpkg --configure -a'' to correct the problem.'
links:
  - https://manpages.ubuntu.com/manpages/noble/man1/dpkg.1.html
  - https://manpages.ubuntu.com/manpages/noble/man8/apt-get.8.html
---

## Cause
An installation or update was stopped before it was done, for example by a restart, a full
disk or a closed terminal. Some packages are unpacked, but not set up. `apt` does nothing
until that is finished.

## Fix
1. Finish it:
   `sudo dpkg --configure -a`
   It can ask you something, or take a few minutes. Don't close the terminal.
2. Then let `apt` repair what is missing, and run your own command again:
   `sudo apt install -f`
   Read the list before you say yes. It can also want to remove a package.
3. If step 1 fails, read what it prints: it names the package and the reason. Also check
   that the disk isn't full: `df -h`

Don't delete files in `/var/lib/dpkg`. They are the list of everything that is installed.
