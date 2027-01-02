---
title: Sabsik
defender:
  - Trojan:Win32/Sabsik.FL.B!ml
  - Trojan:Win32/Sabsik.FL.A!ml
  - Trojan:Script/Sabsik.FL.B!ml
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win32/Sabsik.FL.B!ml
  - https://learn.microsoft.com/en-us/unified-secops/malware-naming
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.microsoft.com/en-us/wdsi/filesubmission
  - https://learn.microsoft.com/en-us/answers/questions/4363412/false-positive-win32-sabsik-ft-a-ml
---

## What it does
Microsoft Defender gives this name to files that look like malware to it, above all to new programs and scripts. Microsoft doesn't say what they do. It can be real, or a false alarm.

## Is it a false alarm?
It can be, and there is a good example. In Microsoft's own forum, somebody made a tiny first program, like every beginner does, with Microsoft's own tools. Defender called it Sabsik. Others wrote that the same happened to them.

So the name alone proves nothing. These questions help more:

- **Who made the file?** If it was you, or a maker that you know, a false alarm is likely.
- **Did you want it?** An invoice, a "video player" or a file that came by itself is a bad sign.
- **Did somebody tell you to turn the antivirus program off for it?** Then take it as real.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**, and click on the entry. Look at the folder: a file in **Downloads** is often only a download that never ran.
2. Choose **Remove**, if you don't need the file.
3. Look a second time: in **Virus & threat protection**, choose **Scan options**, then **Full scan**.

Is it your own program, or from a maker that you trust? Send it to Microsoft as "Incorrectly detected".
[Microsoft: submit a file](https://www.microsoft.com/en-us/wdsi/filesubmission)

## What the name means
**Trojan** is malware that looks like something useful. **Win32** is for Windows, and **Script** is a script. **Sabsik** is the name of the group. Letters like **FL.B** are the version, and **!ml** is a sign that Microsoft uses for itself.

## How you notice it
Only by the warning. Did you open the file, and a black window came up for a moment, or nothing happened at all? That doesn't mean that nothing ran. Then do the steps on this page.
