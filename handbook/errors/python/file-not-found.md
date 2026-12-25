---
title: Python can't find a file or folder
match:
  - 'FileNotFoundError: \[Errno 2\] No such file or directory'
  - 'FileNotFoundError: \[WinError [23]\]'
example:
  - 'FileNotFoundError: [Errno 2] No such file or directory: ''data.csv'''
  - 'FileNotFoundError: [WinError 2] The system cannot find the file specified'
links:
  - https://docs.python.org/3/library/pathlib.html
  - https://docs.python.org/3/library/subprocess.html#subprocess.run
---

## Cause
The path in the message doesn't exist. Often the file is there, but Python looks in
another folder: a path like `data.csv` starts at the folder where you ran the command,
and not at the folder of your script.

## Fix
1. See where Python looks: `print(Path("data.csv").resolve())`
2. Start the path at the folder of your script. Then it works from everywhere:
   ```python
   from pathlib import Path

   file = Path(__file__).parent / "data.csv"
   text = file.read_text(encoding="utf-8")
   ```
3. If you write a new file, its folder must exist. Create it first:
   `Path("reports").mkdir(parents=True, exist_ok=True)`
4. Check the real name. Windows often hides the ending, so `data.csv` can be
   `data.csv.txt`. On Linux, capital letters matter too.
5. If the line in your code is `subprocess.run`, the program isn't installed, or isn't
   in the `PATH`. With a list, every part is its own text:
   `subprocess.run(["git", "status"])` and not `subprocess.run(["git status"])`
