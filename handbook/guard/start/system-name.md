---
title: It has the name of a part of Windows, but starts from another folder
match:
  - '[\\/](audiodg|cmd|conhost|cscript|csrss|ctfmon|dllhost|dwm|explorer|fontdrvhost|lsaiso|lsass|mshta|msiexec|powershell|regsvr32|rundll32|runtimebroker|searchindexer|services|sihost|smss|spoolsv|svchost|taskhostw|taskmgr|userinit|wininit|winlogon|wmiprvse|wscript)\.exe\b'
except:
  - '([a-z]:[\\/]windows|drive_c[\\/]windows|%windir%|%systemroot%|(^|[\s"'',=])\\systemroot)[\\/](system32|sysnative|syswow64|sysarm32|sychpe32)[\\/](wbem[\\/]|windowspowershell[\\/]v1\.0[\\/])?(audiodg|cmd|conhost|cscript|csrss|ctfmon|dllhost|dwm|explorer|fontdrvhost|lsaiso|lsass|mshta|msiexec|powershell|regsvr32|rundll32|runtimebroker|searchindexer|services|sihost|smss|spoolsv|svchost|taskhostw|taskmgr|userinit|wininit|winlogon|wmiprvse|wscript)\.exe\b'
  - '([a-z]:[\\/]windows|drive_c[\\/]windows|%windir%|%systemroot%)[\\/]explorer\.exe\b'
unsafe:
  - 'C:\Users\Sara\AppData\Roaming\Microsoft\svchost.exe'
  - '"C:\ProgramData\Intel\lsass.exe" -k netsvcs'
  - 'C:\Users\Sara\AppData\Local\Microsoft\Windows\System32\svchost.exe'
  - 'C:\Windows\csrss.exe'
safe:
  - '%SystemRoot%\System32\svchost.exe -k netsvcs -p'
  - '%windir%\system32\rundll32.exe /d srrstr.dll,ExecuteScheduledSPPCreation'
  - 'C:\WINDOWS\system32\userinit.exe,'
  - '%windir%\System32\WindowsPowerShell\v1.0\powershell.exe -NoProfile -File "C:\Program Files\Backup\backup.ps1"'
  - 'C:\Windows\explorer.exe'
  - '"C:\Program Files\Explorer++\Explorer++.exe"'
  - 'C:\Windows\Sysnative\cmd.exe /c "C:\Program Files (x86)\Backup\start.bat"'
links:
  - https://attack.mitre.org/techniques/T1036/005/
---

## Why it is suspicious
Malware likes the names of the parts of Windows, like `svchost.exe` or `lsass.exe`, because
everybody has seen them in the Task Manager. The real ones are in `C:\Windows\System32`, and Windows
starts most of them itself. This one starts from another folder.

## What to do
1. Don't delete anything yet, and don't type a password on this computer.
2. Scan the whole computer with your antivirus program, like Microsoft Defender on Windows.
3. If it finds something, change your passwords from another device. In each account, also choose to
   sign out on all devices.
4. If it finds nothing, or you have no antivirus program, it can still be malware. Turn this entry
   off: it is in the Task Manager of Windows, under `Startup apps`. Let somebody look at it who
   knows computers well, before you start the computer again.
