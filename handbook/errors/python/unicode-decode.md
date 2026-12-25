---
title: Python couldn't read a file as UTF-8
match: 'UnicodeDecodeError: ''utf-8'' codec can''t decode byte'
example: 'UnicodeDecodeError: ''utf-8'' codec can''t decode byte 0xe9 in position 3: invalid continuation byte'
links: https://docs.python.org/3/howto/unicode.html
---

## Cause
Python tried to read bytes as UTF-8 text, but the data uses a different text
encoding (such as Windows-1252 or Latin-1) or is actually a binary file (like a
ZIP, image, or Excel file).

## Fix
1. Pass the file's real encoding when opening it:
   ```python
   with open("data.csv", encoding="cp1252") as f:
       text = f.read()
   ```
2. Open the file in binary mode (`"rb"`) if it is not plain text (images, archives,
   or pickled data).
3. Only if you cannot know the encoding and can accept lost characters, pass
   `errors="replace"` (this silently replaces unreadable bytes with `�`).
