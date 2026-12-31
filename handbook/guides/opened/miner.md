---
title: What to do after a miner ran
links:
  - https://www.microsoft.com/en-us/security/blog/2022/08/18/hardware-based-threat-defense-against-increasingly-complex-cryptojackers/
  - https://www.ncsc.gov.uk/guidance/hacked-device-action-to-take
---

## Why it matters
A miner uses your computer to make money for somebody else. It is loud and slow, but it mostly doesn't want your files. The problem is how it came in: other malware can use the same way.

## Steps
1. **Take this computer offline.** Pull the network cable out and turn the Wi-Fi off. Without the internet, a miner earns nothing.
2. **Look at the whole computer.** In Windows, open Windows Security, Virus & threat protection, and Scan options, and choose Full scan. With ClamAV, `oopsdex guard --scan ~` looks at all your files. Remove what it finds. Restart, and look once more. Miners like to come back at the next start.
3. **See what starts by itself.** This shows the programs that start with your computer, and which of them look strange. It only looks.
   ```sh
   oopsdex guard
   ```
4. **Find out how it came in.** Think of the last things that you installed: a cracked program, a cheat for a game, an extension for the browser. Remove it. It would bring the miner back.
5. **Install all updates.** Now you can go online again. On a server, miners mostly come through a hole that has had an update for a long time, or through a weak password.
6. **Change your passwords to be sure.** Miners often come together with malware that steals passwords. Use another device, and start with your email.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
7. **Do you rent a server?** Look at your bill and at the list of your machines. Attackers often start new ones with your money. Then replace all keys of your cloud.
   [AWS: when keys are stolen](https://repost.aws/knowledge-center/potential-account-compromise)
