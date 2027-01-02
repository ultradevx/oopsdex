---
title: Wacatac
defender:
  - Trojan:Win32/Wacatac.B!ml
  - Trojan:Script/Wacatac.B!ml
  - Trojan:Win32/Wacatac
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win32/Wacatac.B!ml
  - https://learn.microsoft.com/en-us/unified-secops/malware-naming
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.microsoft.com/en-us/wdsi/filesubmission
  - https://github.com/shader-slang/slang/issues/14848
---

## What it does
Microsoft Defender gives this name to many different trojans, not to one program. They can steal data, download more malware, or open a door for ransomware. Sometimes it is a false alarm.

## Is it a false alarm?
Both happen, and the name alone doesn't tell you which one it is. What counts is the file, and where it came from.

**Take it as real if** the file is a crack, a key generator or a cheat for a game, if it came by email, or if you don't know it. Microsoft says that these trojans often come with cracked software, pirated films and fake emails.

**It can be a false alarm if** you downloaded the file from the website of its maker. The open project Slang, a tool for graphics, has a report about exactly this name for its own program. It explains it like this: the file is new, few people have it, and it has no signature.

If you aren't sure, leave it in the quarantine. It can't do anything there, and you can still bring it back later. You can also send the file to Microsoft, on the page "Submit a file", and choose "Incorrectly detected". Then Microsoft gets a copy of it, so don't do this with private files.

## What the name means
- **Trojan** is malware that looks like something useful.
- **Win32** means that it is for Windows. With **Script**, it is a script, and not a program.
- **Wacatac** is the name of the group.
- **B** is the version.
- **!ml** is a sign that Microsoft uses for itself. It doesn't say how dangerous the file is.

## How to remove it
Open **Windows Security**, then **Virus & threat protection**, then **Protection history**. Click on the entry. It says what happened, and which file it was:

1. **Threat blocked** or **Threat quarantined:** Defender stopped it. Choose **Remove**. If you never opened the file, there is mostly nothing more to do.
2. **Threat found - action needed:** choose **Quarantine**. Don't choose "Allow on device", if you aren't completely sure.
3. **You opened the file before the warning came?** Then it may have run. Do the steps below.

## How you notice it
Mostly by this warning. Microsoft also names these signs: the computer freezes often, Defender is suddenly off, new files with strange names are in the folders AppData or Temp, or the internet is busy while you do nothing. Each of them can also have a harmless reason.

Does the warning come back again and again? Look in **Protection history** which file it is. It can be the same download in another folder, or on a USB stick. If it is always a new file, something on the computer makes it. Then start the offline scan: in **Virus & threat protection**, choose **Scan options** and **Microsoft Defender Antivirus (offline scan)**. Save what you have open, because the computer restarts.
