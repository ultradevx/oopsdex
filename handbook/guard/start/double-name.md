---
title: It pretends to be a document
match:
  - '\.(pdf|docx?|xlsx?|jpe?g|png|txt|mp4|zip)\s*\.(exe|scr|com|pif|bat|cmd|js|vbs|lnk)\b'
unsafe:
  - 'C:\Users\Sara\AppData\Roaming\invoice.pdf.exe'
  - '"C:\Users\Sara\Documents\photo.jpg.scr"'
safe:
  - '"C:\Program Files\Reader\reader.exe" C:\Users\Sara\invoice.pdf'
  - 'C:\Tools\pdf.exe'
links:
  - https://attack.mitre.org/techniques/T1036/007/
---

## Why it is suspicious
Windows hides the last part of a name, so `invoice.pdf.exe` looks like `invoice.pdf`. A document never
starts by itself, and a good program doesn't call itself one.

## What to do
1. Don't delete anything yet, and don't type a password on this computer.
2. Scan the whole computer with your antivirus program, like Microsoft Defender on Windows.
3. If it finds something, change your passwords from another device. In each account, also choose to
   sign out on all devices.
4. If it finds nothing, or you have no antivirus program, it can still be malware. Turn this entry
   off: it is in the Task Manager of Windows, under `Startup apps`. Let somebody look at it who
   knows computers well, before you start the computer again.
