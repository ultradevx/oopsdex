---
title: A disk is still in use and can't be unmounted
match: 'umount: .+: (target|device) is busy'
example: 'umount: /mnt/data: target is busy.'
links:
  - https://manpages.ubuntu.com/manpages/noble/man8/umount.8.html
  - https://manpages.ubuntu.com/manpages/noble/man1/fuser.1.html
---

## Cause
A program has a file open there, or a terminal is inside the folder. This can also be the
terminal in which you type. Another disk that is mounted below the folder counts too.

## Fix
1. Leave the folder, in all terminals: `cd ~`
2. See who uses it:
   `sudo lsof +f -- /mnt/data`
   or `sudo fuser -vm /mnt/data`
   Close this program the normal way, or stop it with the number under `PID`: `kill 1234`
3. No program in the list? See if something is mounted below: `findmnt -R /mnt/data`
   This unmounts all of it: `sudo umount -R /mnt/data`
4. After step 1 or 2, try again: `sudo umount /mnt/data`

`umount -l` only hides the folder. Programs still write to the disk, so you can lose data
if you then unplug it. `fuser -k` stops every program there at once, without a question.
