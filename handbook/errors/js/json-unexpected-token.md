---
title: The code expected JSON, but the server sent an HTML page
match:
  - 'Unexpected token ''<'', .* is not valid JSON'
  - 'Unexpected token < in JSON at position '
example:
  - 'SyntaxError: Unexpected token ''<'', "<!DOCTYPE "... is not valid JSON'
  - 'SyntaxError: Unexpected token < in JSON at position 0'
links:
  - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Errors/JSON_bad_parse
  - https://developer.mozilla.org/en-US/docs/Web/API/Response/ok
---

## Cause
The answer starts with `<`, so it is a web page and not JSON. Usually it is an error
page or a login page, or the address in `fetch` is wrong.

## Fix
1. Look at what really came back. In the browser, open the developer tools, and click
   the request in the Network tab. Or check it in the code:
   ```js
   const response = await fetch('/api/prices');
   if (!response.ok) throw new Error(response.status + ' ' + response.url);
   const prices = await response.json();
   ```
2. Status 404: correct the address. If the API runs on another port than the page,
   `/api/prices` goes to the wrong server. That one may even answer with its start
   page and status 200.
3. Status 401 or 419, or a login page: the request needs a login or a token.
4. Status 500: the real error is in the log of the server.
5. Many frameworks send their errors as JSON too if you ask for it:
   `fetch('/api/prices', { headers: { Accept: 'application/json' } })`
