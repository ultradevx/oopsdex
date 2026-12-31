---
title: What to do after very deep malware ran
links:
  - https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-offline
  - https://support.microsoft.com/en-us/windows/experience/backup-recovery/recovery-options-in-windows
  - https://media.defense.gov/2023/Jun/22/2003245723/-1/-1/0/CSI_BlackLotus_Mitigation_Guide.PDF
---

## Why it matters
This malware hides below the system, where programs can't see it. So a computer can look normal and still have it. A look from outside, or a new installation, is the only way.

## Steps
1. **Take this computer offline.** Pull the network cable out and turn the Wi-Fi off. Don't log in to anything on it any more.
2. **Don't trust what it shows.** Such malware can hide from every program that runs on this computer, also from the antivirus program and from Oopsdex. "Nothing found" means very little here.
3. **Find your recovery key first.** After the next step, Windows can ask for the key of your encrypted disk. Look for it on another device, at aka.ms/myrecoverykey, and write it on paper. If your disk is encrypted and you don't find the key, don't do the next step.
4. **Look from outside.** Save your work. In Windows, open Windows Security, Virus & threat protection, and Scan options. Choose Microsoft Defender Antivirus (offline scan). It restarts the computer, and looks before Windows starts.
   [Microsoft: the offline scan](https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-offline)
5. **Change your passwords on another device.** Email first, then bank, then the rest. Then end all sessions in the security settings of each account.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
6. **Save your own files.** Copy only documents and pictures to an external disk. Leave programs where they are.
7. **Install from a USB stick.** Make the stick on another computer, start this one from it, and delete everything on the disk. The reset that is inside of Windows isn't enough here.
   [Microsoft: install Windows again](https://support.microsoft.com/en-us/windows/experience/backup-recovery/recovery-options-in-windows)
8. **Update the firmware.** That is the small program that runs before the system. Get it from the website of the company that made your computer. Then turn Secure Boot on, if it was off.
   [NSA: malware below Windows](https://media.defense.gov/2023/Jun/22/2003245723/-1/-1/0/CSI_BlackLotus_Mitigation_Guide.PDF)
9. **It is still there?** A few kinds live in the chips of the computer and survive a new disk. Then ask the company that made it, or don't use this computer any more.
