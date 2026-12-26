---
title: Python isn't allowed to open this file
match: '\bPermissionError: \[Errno 13\] Permission denied'
example: 'PermissionError: [Errno 13] Permission denied: ''report.xlsx'''
links:
  - https://docs.python.org/3/library/exceptions.html#PermissionError
---

## Cause
The system doesn't let your program use this path. On Windows, the path is often a folder
and not a file, or another program such as Excel has the file open. The file can also be
read-only or belong to another user.

## Fix
1. Close the file in Excel or in any other program, and run the code again.
2. Check that the path ends with a file name: `open("reports/report.csv")`, not
   `open("reports")`
3. Remove the read-only setting, or save the file in a folder of your own.
4. On Linux and macOS, see who owns it: `ls -l report.csv`

Avoid `sudo python` and `chmod 777` as a first fix. They give far more rights than the
program needs.
