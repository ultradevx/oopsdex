---
title: uTorrent
defender:
  - PUA:Win32/uTorrent_BundleInstaller
  - PUABundler:Win32/uTorrent_BundleInstaller
  - PUA:Win32/Utorrent
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=PUABundler:Win32/uTorrent_BundleInstaller
  - https://support.microsoft.com/en-us/windows/protect-your-pc-from-potentially-unwanted-applications-c7668a25-174e-3b78-0191-faf0607f7a6e
  - https://learn.microsoft.com/en-us/unified-secops/criteria
  - https://torrentfreak.com/utorrent-flagged-as-threat-by-microsoft-and-anti-virus-vendors-180312/
---

## What it does
uTorrent downloads files from other people. Microsoft Defender warns about its installer, because it offers other programs while you install it. It is unwanted software and not a virus.

## Is it a false alarm?
No, but it isn't a virus either. **PUA** means "potentially unwanted application", and Microsoft says itself that this isn't malware. **Bundle** says why: the installer brings offers for other programs with it.

The makers of uTorrent say that you can say no to each offer. That is right, but it's easy to click too fast.

The warning is about the program. It says nothing about the files that you download with it. Those come from strangers, and they can be anything.

## What to do now
**You don't need it:** open **Settings**, then **Apps**, then **Installed apps**, and remove uTorrent. Look at the other programs from the same day too. Is there one that you don't know? Remove it.

**You want to keep it:** in **Protection history**, open the entry and choose what should happen. Until you choose, Defender only blocks it, and the warning can come again.

**You want to download torrents without the offers:** qBittorrent is free and open source. Get it only from its own website.

Then look at your browser: is the start page still yours, and do you know all extensions? Such offers often change them.

## How you notice it
By the warning while you download or install it. Windows has this protection in **App & browser control**, then **Reputation-based protection settings**. Leave it on. It also stops installers that are worse than this one.
