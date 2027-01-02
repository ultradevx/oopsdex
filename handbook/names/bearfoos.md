---
title: Bearfoos
defender:
  - Trojan:Win32/Bearfoos.A!ml
  - Trojan:Win32/Bearfoos.B!ml
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win32/Bearfoos.A!ml
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.microsoft.com/en-us/wdsi/filesubmission
  - https://users.rust-lang.org/t/trojan-win32-bearfoos-a-ml/137445
  - https://github.com/MatthewGriffin/TimeLogger/issues/166
---

## What it does
Microsoft Defender gives this name to programs that look like a trojan to it. Microsoft doesn't say what they do. It often hits small new programs, and also ones that people wrote themselves.

## Is it a false alarm?
Often, if the program is new, small and open source. Not always. Ask yourself who made the file:

**You made it yourself?** Then it is probably a false alarm. In the forum of the programming language Rust, somebody built their own program, and Defender deleted it. The same happens to people with other languages.

**It is from a small project, like on GitHub?** Look for "Bearfoos" in the issues of the project. Did others report it too, and does its maker answer? Only load it from the page of the project itself, because copies with malware exist.

**It is a crack, a cheat or a file from a stranger?** Then take it as real. Pages for such files like to write "false alarm, turn your antivirus off". Don't do it.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**.
2. Click on the entry with Bearfoos. It says which file it was, and what Defender did with it.
3. Choose **Remove**, if you don't need the file. In the quarantine it can't do anything either.

**Do you build programs, and it is yours?** Send it to Microsoft as "Incorrectly detected". A new version can get the same warning again. A signature for your program helps more in the long run.
[Microsoft: submit a file](https://www.microsoft.com/en-us/wdsi/filesubmission)

## How you notice it
By the warning, and because a program is suddenly gone: Defender moves it into the quarantine while you start or build it. If a program doesn't start any more, and its file isn't there, look into **Protection history**.
