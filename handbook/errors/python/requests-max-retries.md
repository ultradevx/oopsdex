---
title: Python requests couldn't connect to the server
match: 'Max retries exceeded with url'
example: 'requests.exceptions.ConnectionError: HTTPConnectionPool(host=''localhost'', port=8000): Max retries exceeded with url: /api/posts'
links:
  - https://requests.readthedocs.io/en/latest/user/quickstart/#errors-and-exceptions
  - https://requests.readthedocs.io/en/latest/user/advanced/#timeouts
---

## Cause
It sounds like too many requests, but mostly not even the first one worked: `requests`
doesn't try again on its own. The real reason is at the end of the line, after
"Caused by".

## Fix
1. Read the text after "Caused by":
   - "refused": nothing runs on this port. Start the server, and check the port.
   - "Failed to resolve" or "getaddrinfo failed": the name has a typo, or there is no
     internet.
   - "timed out": the server is off, or a firewall blocks you.
   - "CERTIFICATE_VERIFY_FAILED": Python doesn't trust the certificate of the server.
2. In Docker, `localhost` is the container itself. Use the name of the other service, like
   `http://api:8000`. For your own computer, use `host.docker.internal`.
3. Try the same address outside of Python: `curl -v http://localhost:8000/api/posts`
4. Always set a time limit, and handle the error:
   ```python
   try:
       response = requests.get(url, timeout=10)
   except requests.exceptions.ConnectionError:
       print("The server can't be reached")
   ```

Don't write `verify=False` for a certificate error. Somebody in between could then read
and change everything, also passwords.
