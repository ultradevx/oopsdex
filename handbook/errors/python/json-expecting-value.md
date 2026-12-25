---
title: Python got something that isn't JSON
match: 'JSONDecodeError: Expecting value: line \d+ column \d+'
example:
  - 'json.decoder.JSONDecodeError: Expecting value: line 1 column 1 (char 0)'
  - 'requests.exceptions.JSONDecodeError: Expecting value: line 1 column 1 (char 0)'
links:
  - https://docs.python.org/3/library/json.html#json.JSONDecodeError
  - https://requests.readthedocs.io/en/latest/user/quickstart/#json-response-content
---

## Cause
Python should read JSON, but the text is something else. With `line 1 column 1`, already
the first character is wrong. Mostly the text is empty, or it's an HTML page with an
error.

## Fix
1. If it comes from a server, look at the answer before you read it:
   ```python
   response = requests.get(url, timeout=10)
   print(response.status_code, response.text[:200])
   response.raise_for_status()
   data = response.json()
   ```
   With a status like 401, 404 or 500, fix that first. With 204, there is no text at all.
2. If the answer starts with `<`, it's HTML. Often the address is wrong, or you need to
   log in.
3. If it comes from a file, check that it isn't empty. A file that was opened with `"w"`
   is empty at once, also if you want to read it after that.
4. You can read a file only once. After `file.read()`, `json.load(file)` gets an empty
   text. Use `json.loads(text)` with the text that you already have.
5. If the message has another line or column, look at exactly this place. Python's `None`,
   `True` and `'text'` aren't JSON. There, it's `null`, `true` and `"text"`.
