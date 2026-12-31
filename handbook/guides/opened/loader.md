---
title: What to do after a loader ran
links:
  - https://learn.microsoft.com/en-us/defender-xdr/malware-naming
  - https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take
---

## Why it matters
A loader only opens the door. It then downloads other malware, often something that steals passwords or locks files. So what you see first may not be everything.

## Steps
1. **Take this computer offline now.** Pull the network cable out and turn the Wi-Fi off. Then it can't download more.
2. **Is this a computer from work?** Then call the people for the computers now, and do only what they say, even if nothing seems broken. Loaders are how big attacks on companies start, and the first hours count. If it is your own computer, go on with the next step.
3. **Unplug your backups.** Pull out external disks and USB sticks. Ransomware often comes through a loader, sometimes days later.
4. **Act as if passwords are stolen.** Take another device. Change your email password first, then bank, then the rest. Nobody knows what the loader already brought.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
5. **End all sessions.** In the security settings of each account, look for Sign out everywhere, or for the list of your devices. Stolen cookies work without a password.
6. **Look at the whole computer.** In Windows, open Windows Security, Virus & threat protection, and Scan options, and choose Full scan. With ClamAV, `oopsdex guard --scan ~` looks at all your files. Write down every name that it finds. Oopsdex can show what each one does.
7. **Install the computer again, if you can.** With a loader, nobody can say that everything was found. Save your own files, but no programs, and install the system again.
   [NCSC: clean a hacked device](https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take)
