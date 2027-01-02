---
title: Phish
defender:
  - Trojan:HTML/Phish
  - Trojan:HTML/Phish!pz
  - Trojan:Script/Phish
systems:
  - Windows
  - macOS
  - Linux
links:
  - https://www.microsoft.com/en-us/wdsi/threats/malware-encyclopedia-description?Name=Trojan:HTML/Phish
  - https://learn.microsoft.com/en-us/unified-secops/malware-naming
  - https://support.microsoft.com/en-us/windows/protection-history-f1e5fd95-09b4-46d1-b8c7-1059a1e09708
  - https://www.ncsc.gov.uk/guidance/recovering-a-hacked-account
---

## What it does
A fake page that asks for your password, like a copy of the login of Microsoft or of your bank. It is a page and not a program, so it doesn't change your computer. What you type into it goes to criminals.

## Is it a false alarm?
Rarely, if the file came by email. Look at the folder in the **Protection history** of Windows Security:

- **A download or an attachment,** like `Invoice.html`: this is the normal way. A real bill is a PDF, and never a page that asks for your password.
- **A folder with "Cache" in it:** your browser kept a part of a website that you saw. You didn't have to download anything for that.
- **The folder of your email program:** the email is there, but maybe you never opened it.

**The important question isn't if the file is still there, but if you typed something into the page.**

## What to do now
**You typed nothing:** choose **Remove** at the entry, and delete the email. Was it in the cache? Empty the cache of your browser too. That's all.

**You typed a password:** be quick now.

1. Change this password, on the real website. Write its address yourself, and don't use the link.
2. Change it everywhere else where you use the same one.
3. End all sessions in the security settings of the account, and turn on two-step login.
4. Look into your email settings for forwarding rules that you didn't make, and delete them.

**You typed your card or a code from your bank:** call the bank now, and let them block it.

**It was the account from work:** tell the people for the computers right away. That isn't embarrassing, and the first hour counts.

## How it gets in
Almost always by email: a bill, a document that waits for you, a full mailbox, or a parcel. The page is often in the attachment itself. So no strange website is open, and it looks real.

## What the name means
**HTML** is the language of web pages, and **Phish** comes from phishing: fishing for passwords. Microsoft calls it **Trojan** because it looks like something else, and not because a program runs on your computer.
