---
title: CoinMiner
defender:
  - Trojan:Win32/CoinMiner
  - Trojan:Win64/CoinMiner
  - PUA:Win32/CoinMiner
systems: Windows
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win32/CoinMiner
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:Win64/CoinMiner
  - https://learn.microsoft.com/en-us/unified-secops/criteria
  - https://support.microsoft.com/en-us/windows/help-protect-my-pc-with-microsoft-defender-offline-9306d528-64bf-4668-5b80-ff533f183d6c
---

## What it does
Uses your computer to make crypto coins for somebody else. The computer gets slow and loud, and you pay for the power. Microsoft Defender gives this name to many different miners.

## Is it dangerous?
Less than malware that steals or locks something: a miner mostly doesn't want your files. But take it seriously for two reasons. It works all day, so the computer gets hot and slow. And it didn't come alone: what brought the miner can also bring something worse.

**Do you mine coins yourself?** Then the warning can be about your own program. Microsoft also counts normal mining programs as unwanted, in the protection for companies.

## How it gets in
Microsoft says that it often comes together with other software, above all with the installers of cracks and key generators. Cheats for games are another way.

## How you notice it
- The fan is loud and the computer slow, also when you do nothing.
- In the **Task Manager**, one program uses most of the processor or of the graphics card.
- Microsoft saw files like `minerd.exe`, `cg.exe`, `amd_gpu.exe` and `xbox-service.exe`. Some take the name of a real part of Windows, like `svchost.exe`. The real one is in the folder `C:\Windows\System32`.

## How to remove it
1. Open **Windows Security**, then **Virus & threat protection**, then **Protection history**, and choose **Remove** at the entry.
2. Remove the program that brought it. Think of what you installed in the days before: a crack, a cheat, a "free" version.
3. Choose **Scan options**, then **Microsoft Defender Antivirus (offline scan)**. It looks before Windows starts, when the miner doesn't run yet.
4. Does it come back after a restart? Then something starts it again. The free app of Oopsdex shows you everything that starts by itself, and where it is.
