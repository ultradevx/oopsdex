---
title: It lets Windows start a script from a folder for app data
match:
  - '(wscript|cscript|mshta|rundll32|regsvr32|msbuild|installutil)(\.exe)?["'']?\s.*\\(appdata|temp|downloads|public|programdata)\\'
unsafe:
  - 'wscript.exe "C:\Users\Sara\AppData\Roaming\update.vbs"'
  - 'rundll32.exe C:\Users\Public\lib.dll,Start'
safe:
  - 'rundll32.exe C:\Windows\System32\shell32.dll,Control_RunDLL'
  - '"C:\Users\Sara\AppData\Local\Discord\Update.exe" --processStart Discord.exe'
links:
  - https://attack.mitre.org/techniques/T1218/011/
  - https://attack.mitre.org/techniques/T1059/005/
---

## Why it is suspicious
The program that starts is a part of Windows, so it looks harmless. But it runs a file from a folder
where every program can put files. Malware does that because the signature of Windows then counts for it.

## What to do
1. Don't delete anything yet, and don't type a password on this computer.
2. Scan the whole computer with your antivirus program, like Microsoft Defender on Windows.
3. If it finds something, change your passwords from another device. In each account, also choose to
   sign out on all devices.
4. If it finds nothing, or you have no antivirus program, it can still be malware. Turn this entry
   off: it is in the Task Manager of Windows, under `Startup apps`. Let somebody look at it who
   knows computers well, before you start the computer again.
