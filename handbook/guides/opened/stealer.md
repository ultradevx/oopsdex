---
title: What to do after a password stealer ran
links:
  - https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account
  - https://www.cisa.gov/news-events/cybersecurity-advisories/aa25-141b
---

## Why it matters
A stealer copies passwords, cookies and wallets within a few minutes, and then often deletes itself. You can still make all of that worthless, if you change it quickly and in the right order.

## Steps
1. **Take another device.** Use your phone or another computer for the next steps. Don't type a password on this computer. The malware can still be there and read it.
2. **Take this computer offline.** Turn its Wi-Fi off and pull the network cable out. It can stay on.
3. **Change your email password first.** Whoever has your email can reset all your other passwords. Also look in its settings for forwarding rules that you didn't make, and delete them.
   [NCSC: recover a hacked account](https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account)
4. **End all sessions.** Stolen cookies open your accounts without a password. In the security settings of each account, look for Sign out everywhere, or for the list of your devices. Start with email, Google, Apple and Microsoft.
   [Microsoft: sign out everywhere](https://support.microsoft.com/en-gb/accounts-billing/manage/how-to-sign-out-of-your-microsoft-account-everywhere)
5. **Then change your other passwords.** First bank and PayPal, then shops that know your card, then the rest. Each account gets its own new password. Every password that was saved in the browser counts as stolen.
6. **Turn on two-step login.** Then a stolen password isn't enough any more. An app or a security key is better than a text message.
7. **Call your bank.** Do this if you used online banking on this computer, or if a card was saved in the browser. Ask them to block the card, and look for payments that you don't know.
8. **Move your crypto coins.** Make a new wallet with new recovery words on another device, and send everything there. A new password for the old wallet doesn't help.
   [Ethereum: help after a theft](https://ethereum.org/community/support/scams/)
9. **You write software? Replace your keys.** Delete your tokens and SSH keys at GitHub, npm and your cloud, and make new ones on another device. Files like .env and .npmrc count as stolen too.
   [GitHub: replace your keys](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/updating-your-github-access-credentials)
10. **Clean this computer last.** In Windows, open Windows Security, Virus & threat protection, and Scan options, and choose Full scan. With ClamAV, `oopsdex guard --scan ~` looks at all your files. The surest way is a new installation of the system. Only then log in here again.
