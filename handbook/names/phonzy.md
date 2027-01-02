---
title: Phonzy
defender:
  - Trojan:Win32/Phonzy.A!ml
  - Trojan:Script/Phonzy.A!ml
  - Trojan:Win32/Phonzy.B!ml
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win32/Phonzy.A!ml
  - https://learn.microsoft.com/en-us/unified-secops/malware-naming
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.microsoft.com/en-us/wdsi/filesubmission
  - https://forums.advancedcombattracker.com/discussion/417/3-8-0-283-update-prompts-trojan-script-phonzy-a-ml-from-windows-defender
---

## What it does
Microsoft Defender gives this name to files that look like a trojan to it. Microsoft doesn't say what they do, so nobody can read it from the name. Sometimes it is a false alarm.

## Is it a false alarm?
It can be. Microsoft's own page about Phonzy only says that such a file can do "a number of actions", and that there are no technical details. So look at the file, and not at the name:

- **Where did it come from?** A file from the website of its maker is a better sign than one from a video, a chat or a page with cracked programs.
- **Did it work until yesterday?** Then an update of Defender or of the program can be the reason. In 2024, this happened to Advanced Combat Tracker, a program for players. A user wrote that the warning was gone after the next update of Defender.
- **Did you look for it at all?** A file that you never wanted is a bad sign, even if its name looks normal.

Not sure? Leave it in the quarantine. It can't do anything there.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, and choose **Check for updates** below the updates for the protection. An old list can be wrong.
2. Open **Protection history** and click on the entry. It shows the file and its folder.
3. You don't need the file? Choose **Remove**.
4. You need it, and it is from its maker? Download it again from there. If Defender still stops it, send it to Microsoft and wait for the answer, before you allow it.
   [Microsoft: submit a file](https://www.microsoft.com/en-us/wdsi/filesubmission)

## What the name means
**Trojan** is malware that looks like something useful. **Win32** is for Windows, and **Script** is a script, often a part of a website or of a program. **Phonzy** is only the name of the group. **A** or **B** is the version. **!ml** is a sign that Microsoft uses for itself.

## How you notice it
Only by the warning. Microsoft names a slow computer, crashes and a full disk as signs, but it writes the same for many other names. They don't prove anything.
