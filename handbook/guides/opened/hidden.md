---
title: What to do after very deep malware ran
links:
  - https://support.microsoft.com/en-gb/windows/help-protect-my-pc-with-microsoft-defender-offline-9306d528-64bf-4668-5b80-ff533f183d6c
  - https://support.microsoft.com/en-us/windows/experience/backup-recovery/recovery-options-in-windows
  - https://media.defense.gov/2023/Jun/22/2003245723/-1/-1/0/CSI_BlackLotus_Mitigation_Guide.PDF
---

## Why it matters
This malware hides below the system, where programs can't see it. So a computer can look normal and still have it. A look from outside, or a new installation, is the only way.

## Steps
1. **Take this computer offline.** Pull the network cable out and turn the Wi-Fi off. Don't log in to anything on it any more.
2. **Don't trust what it shows.** Such malware can hide from every program that runs on this computer, also from the antivirus program and from Oopsdex. "Nothing found" means very little here.
3. **Look from outside.** In Windows, open Windows Security, Virus & threat protection, and Scan options. Choose Microsoft Defender Antivirus (offline scan). It looks before Windows starts.
   [Microsoft: the offline scan](https://support.microsoft.com/en-gb/windows/help-protect-my-pc-with-microsoft-defender-offline-9306d528-64bf-4668-5b80-ff533f183d6c)
4. **Change your passwords on another device.** Email first, then bank, then the rest. Then end all sessions in the security settings of each account.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
5. **Save your own files.** Copy only documents and pictures to an external disk. Leave programs where they are.
6. **Install from a USB stick.** Make the stick on another computer, start this one from it, and delete everything on the disk. The reset that is inside of Windows isn't enough here.
   [Microsoft: install Windows again](https://support.microsoft.com/en-us/windows/experience/backup-recovery/recovery-options-in-windows)
7. **Update the firmware.** That is the small program that runs before the system. Get it from the website of the company that made your computer. Then turn Secure Boot on, if it was off.
   [NSA: malware below Windows](https://media.defense.gov/2023/Jun/22/2003245723/-1/-1/0/CSI_BlackLotus_Mitigation_Guide.PDF)
8. **It is still there?** A few kinds live in the chips of the computer and survive a new disk. Then ask the company that made it, or don't use this computer any more.
