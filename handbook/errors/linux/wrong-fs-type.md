---
title: Linux can't read the file system of this disk
match: 'mount: .*wrong fs type, bad option, bad superblock on '
example: 'mount: /mnt/data: wrong fs type, bad option, bad superblock on /dev/loop4, missing codepage or helper program, or other error.'
links:
  - https://manpages.ubuntu.com/manpages/noble/man8/mount.8.html
  - https://manpages.ubuntu.com/manpages/noble/man8/e2fsck.8.html
---

## Cause
One message for many reasons: you took the whole disk instead of its partition, the type
or an option is wrong, or the file system is damaged. A new disk has none at all.

## Fix
1. Let the kernel say the real reason, right after the error: `sudo dmesg | tail`
2. See what is on the disk: `lsblk -f`, or `sudo blkid /dev/sdb1`
   - Mount the partition, like `/dev/sdb1`, not the disk `/dev/sdb`.
   - Leave out `-t`, or use the type that you see there. Check `/etc/fstab` too.
3. `Unknown parameter 'uid'` in step 1 means that this file system has no such option.
   Remove it. `uid=` works for FAT, but not for ext4.
4. `Filesystem has duplicate UUID` means that a copy of this XFS disk is already mounted:
   `sudo mount -o nouuid /dev/sdb1 /mnt/data`
5. Is an ext4 file system damaged? Only look first: `sudo fsck.ext4 -n /dev/sdb1`
   Then repair it: `sudo e2fsck /dev/sdb1`
   This changes the disk. If you have no backup of important files, copy the disk before.

`mkfs` makes this error go away, but it deletes everything. Use it only for an empty disk.
