---
title: Protect the login
version: Windows 11
opens: 'ms-settings:signinoptions'
links:
  - https://support.microsoft.com/en-us/windows/security/configure-windows-hello
  - https://learn.microsoft.com/en-us/troubleshoot/windows-server/user-profiles-and-logon/turn-on-automatic-logon
---

## Why it matters
Without a PIN or a password, everybody who sits down at your computer can read your files and use your accounts.

## Steps
1. **Open the settings.** Click on Start, then on Settings, on Accounts, and on Sign-in options.
2. **Set up a PIN.** Click on PIN (Windows Hello), and then on Set up. Take at least 6 numbers, and not your birthday. If you see Change PIN, you already have one.
3. **Ask for it after a break.** On the same page, find the question when Windows should require you to sign in again. Choose When PC wakes up from sleep, or Every time. Your computer shows only one of them. Don't choose Never. If you can't change it, Windows decides it already.
4. **Does Windows start without asking?** Then somebody turned on the automatic login. Its password is in your computer where other programs can read it. This page of Microsoft says how it was turned on: set AutoAdminLogon back to 0, or ask somebody who knows Windows.
   [Microsoft: automatic login](https://learn.microsoft.com/en-us/troubleshoot/windows-server/user-profiles-and-logon/turn-on-automatic-logon)
5. **Lock it when you go.** Press the Windows key and L. It takes one second.
