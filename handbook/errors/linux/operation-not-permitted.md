---
title: Linux doesn't let you change this file, maybe even as root
match:
  - '\b(rm|mv|cp|ln|touch|chmod|chown|chgrp|rmdir|mkdir): (can.{1,3}t|changing|setting|preserving|failed to) .+: Operation not permitted'
  - 'chmod: Operation not permitted \(os error 1\)'
example:
  - 'rm: cannot remove ''file'': Operation not permitted'
  - 'chown: changing ownership of ''file'': Operation not permitted'
  - 'chmod: Operation not permitted (os error 1)'
links:
  - https://manpages.ubuntu.com/manpages/noble/man1/chattr.1.html
  - https://manpages.ubuntu.com/manpages/noble/man7/capabilities.7.html
---

## Cause
Only root may give a file to another user. In a folder like `/tmp`, you can only delete
your own files. If it also fails as root, the file is often locked with a flag, or you are
in a container that isn't allowed to do this.

## Fix
1. Not root? See who owns the file, and use `sudo` if you really want to change it:
   `ls -l file`
2. As root, look at the flags: `lsattr file`, or `lsattr -d folder` for a folder.
   - `i` means that nobody can change it: `sudo chattr -i file`
   - `a` means that you can only add to it: `sudo chattr -a file`

   Somebody or a program set this on purpose. Find out why first. Set it again afterwards
   with `sudo chattr +i file`.
3. In a container with `--cap-drop`, root has fewer rights. `chown` needs this one:
   `docker run --cap-add=CHOWN ...`
4. On a USB stick with FAT, files have no owner, so `chown` can't work. Choose the owner
   when you mount it: `sudo mount -o uid=1000 /dev/sdb1 /mnt`

`chmod 777` doesn't help here.
