---
title: Contebrew
defender:
  - Program:Win32/Contebrew.A!ml
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Program:Win32/Contebrew.A!ml
  - https://learn.microsoft.com/en-us/unified-secops/malware-naming
  - https://learn.microsoft.com/en-us/unified-secops/criteria
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.microsoft.com/en-us/wdsi/filesubmission
  - https://www.nexusmods.com/stalker2heartofchornobyl/articles/274
---

## What it does
Microsoft Defender gives this name to software that it doesn't trust, mostly installers, mods and small programs. It starts with "Program" and not with "Trojan", so Microsoft counts it as unwanted software.

## Is it a false alarm?
It can be, above all with installers and mods for games. The makers of a mod for STALKER 2 sent their file to Microsoft. They write that Microsoft found no malware in it.

But it can also be right. For Microsoft, software is unwanted if it does things like these:

- It changes your browser, or opens windows that you didn't ask for.
- It tells you about problems that don't exist, and wants money for the repair.
- It brings other programs with it.
- You can't remove it in the normal way.

Does one of them fit? Then remove it, also if it isn't a virus.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**, and choose **Remove** at the entry.
2. Was the program installed already? Open **Settings**, then **Apps**, then **Installed apps**. Sort them by date, and remove what came on the same day and what you don't know.
3. Look at your browser: is the start page still yours, and do you know all extensions?

You need the program, and it is from its maker? Send the file to Microsoft, and wait for the answer before you allow it.
[Microsoft: submit a file](https://www.microsoft.com/en-us/wdsi/filesubmission)

## What the name means
- **Program** is one of Microsoft's words for unwanted software. Malware has others, like Trojan, Worm or Ransom.
- **Win32** means that it is for Windows.
- **Contebrew** is the name of the group. Microsoft doesn't explain it any further.
- **A!ml** is the version, and a sign that Microsoft uses for itself.
