---
title: AutoKMS
defender:
  - HackTool:Win32/AutoKMS
  - HackTool:Win64/AutoKMS
  - HackTool:Win32/AutoKMS!pz
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=HackTool:Win32/AutoKMS
  - https://learn.microsoft.com/en-us/unified-secops/criteria
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://support.microsoft.com/en-us/windows/help-protect-my-pc-with-microsoft-defender-offline-9306d528-64bf-4668-5b80-ff533f183d6c
---

## What it does
A tool that makes Windows or Office look paid without a license. People mostly start it themselves, or it is already there on a used computer. Other malware can come in the same download.

## Is it dangerous?
The name only says that the tool for the license is there. It doesn't steal your passwords by itself. The danger is what comes with it: these tools are on pages that nobody checks, and the first thing that they tell you is to turn your antivirus program off. Microsoft warns that they can come together with malware.

So it isn't a false alarm. Defender found what it says. **Nobody can tell you from this name that nothing else was in the file.**

## How it gets in
- **You started it,** or somebody who set your computer up for you. Ask that person.
- **The computer was used,** or a small shop installed Windows. Then it can be there since the first day.
- **It was in a download** of Office, Windows or another paid program "for free".

## How you notice it
Microsoft names three signs: a small window of AutoKMS, a file with the name `AutoKMS.log`, and a task that starts it every day. So the warning can come back each day, until the task is gone too.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**, and choose **Remove** at each entry with AutoKMS.
2. Does the warning come back? Open **Task Scheduler** from the start menu, look for a task with AutoKMS or KMS in its name, and delete it.
3. Look for other malware: in **Virus & threat protection**, choose **Scan options**, then **Microsoft Defender Antivirus (offline scan)**. The computer restarts for it.
4. Did you turn something off for the tool, or add an exception? Undo it: **Virus & threat protection settings**, then **Manage settings**.

Afterwards, Windows or Office can ask for a license again. That is normal. LibreOffice is free and opens the files of Office too.
