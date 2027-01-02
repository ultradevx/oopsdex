---
title: Keygen
defender:
  - HackTool:Win32/Keygen
  - HackTool:Win32/Keygen!MSR
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=HackTool:Win32/Keygen
  - https://learn.microsoft.com/en-us/unified-secops/criteria
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://support.microsoft.com/en-us/windows/help-protect-my-pc-with-microsoft-defender-offline-9306d528-64bf-4668-5b80-ff533f183d6c
  - https://www.emsisoft.com/en/blog/34375/emsisoft-releases-new-decryptor-for-stop-djvu-ransomware/
---

## What it does
A program that makes up serial numbers for paid software, so that it works without buying it. It does no harm by itself, but malware often comes in the same download.

## Is it dangerous?
The key generator itself, mostly not. What comes with it, very often. Microsoft writes that malware is often installed along with this tool.

Key generators are also how the most common ransomware for people at home comes in: [STOP/Djvu](https://oopsdex.com/malware/ransomware/stop-djvu/) spreads almost only with them and with cracks. It locks all your photos and documents.

**So it isn't a false alarm.** Pages for such files write "turn your antivirus off, it only complains about the crack". That sentence is exactly what malware needs.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**, and choose **Remove** at the entry.
2. Delete the whole download, also the ZIP file and the folder that you unpacked. Empty the recycle bin.
3. Did you start it? Then remove the program that it was for too, and choose **Scan options**, then **Microsoft Defender Antivirus (offline scan)**. The computer restarts for it.
4. Did you add an exception, or turn the protection off? Turn it on again.

## How you notice it
Mostly only by the warning. Microsoft says the same: there are no other signs. Strange things that start some days later, like a slow computer or files that don't open, can come from what was in the same download.

## How it gets in
You downloaded it, or somebody who uses your computer. It is often in a ZIP file with a password. The password is there so that no antivirus program can look inside before you open it.
