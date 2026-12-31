---
title: What to do after malware ran
links:
  - https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take
  - https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account
---

## Why it matters
Nobody knows exactly what this malware did. So these steps are for the worst case: stolen passwords, and a computer that somebody else can use.

## Steps
1. **Take this computer offline now.** Pull the network cable out and turn the Wi-Fi off. Then it can't send or download more.
2. **Unplug your backups.** Pull out external disks and USB sticks, so that nothing can reach them.
3. **Take another device for your passwords.** Don't type a password on this computer. Change your email password first, then bank, then the rest. Everything that was saved in the browser can be stolen.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
4. **End all sessions.** Stolen cookies open your accounts without a password. In the security settings of each account, look for Sign out everywhere, or for the list of your devices.
5. **Turn on two-step login.** Then a stolen password isn't enough any more. Start with your email and your bank.
6. **Watch your money.** Look at your bank account for the next weeks. If you see a payment that you don't know, call the bank at once.
7. **Look at the whole computer.** In Windows, open Windows Security, Virus & threat protection, and Scan options, and choose Full scan. With ClamAV, `oopsdex guard --scan ~` looks at all your files. Remove what it finds. If you see a name, ask Oopsdex about it, for better steps:
   ```sh
   oopsdex guard --opened "the name that you see"
   ```
8. **Install the computer again, if you can.** That is the surest way. Save your own files, but no programs. Then install the system again.
   [NCSC: clean a hacked device](https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take)
