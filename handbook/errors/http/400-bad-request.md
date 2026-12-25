---
title: The server could not read your request (400)
match:
  - 'responded with a status of 400 \('
  - 'Request failed with status code 400'
example:
  - 'Failed to load resource: the server responded with a status of 400 (Bad Request)'
  - 'AxiosError: Request failed with status code 400'
links: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/400
---

## Cause
The server rejected what you sent. Often the JSON is broken, a field is missing or an
address contains something that is not allowed.

## Fix
1. Open the Network tab (F12), click the red request and read its answer. It often says
   what is wrong.
2. Turn objects into JSON before you send them: `body: JSON.stringify(data)`
3. Add the header `"Content-Type": "application/json"` when you send JSON.
4. Compare the fields you send with the ones the server expects.
