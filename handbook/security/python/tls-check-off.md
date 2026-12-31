---
title: Python doesn't check who it is talking to
files: '*.py'
match:
  - '\b(get|post|put|patch|delete|head|options|request|stream|Client|AsyncClient)\(.*\bverify=False\b'
  - '^\s*verify=False\s*,?\s*\)?\s*(#.*)?$'
  - '\.verify\s*=\s*False\b'
  - 'ssl\._create_unverified_context\b'
  - '\.verify_mode\s*=\s*(ssl\.)?CERT_NONE\b'
  - '\b(get|post|put|patch|delete|head|options|request|stream|Client|AsyncClient|client|send)\(.*\bverify\s*=\s*False\b'
  - '\bverify_ssl\s*=\s*False\b'
  - '\.check_hostname\s*=\s*False\b'
except: '^\s*(async\s+)?def\s'
unsafe:
  - 'requests.get(url, verify=False)'
  - '    verify=False,'
  - 'client = httpx.AsyncClient(verify=False)'
  - 'session.verify = False'
  - 'context = ssl._create_unverified_context()'
  - 'context.verify_mode = ssl.CERT_NONE'
  - 'requests.get(url, verify = False)'
  - 'session.send(prepared, verify=False)'
  - 'boto3.client("s3", verify=False)'
  - 'aiohttp.TCPConnector(verify_ssl=False)'
  - 'ctx.check_hostname = False'
safe:
  - 'requests.get(url)'
  - 'requests.get(url, verify="company-ca.pem")'
  - 'def get(url, verify=False):'
  - 'certificate = load_certificate(path, verify=False)'
  - 'context = ssl.create_default_context(cafile="company-ca.pem")'
fix:
  - title: Check the certificate again
    replace: '(\b(get|post|put|patch|delete|head|options|request|stream|Client|AsyncClient)\(.*\bverify=)False\b'
    with: '${1}True'
    fixed:
      - unsafe: 'requests.get(url, verify=False)'
        fixed: 'requests.get(url, verify=True)'
      - unsafe: 'client = httpx.AsyncClient(verify=False)'
        fixed: 'client = httpx.AsyncClient(verify=True)'
  - title: Use a context that checks it
    replace: '\bssl\._create_unverified_context\(\s*\)'
    with: 'ssl.create_default_context()'
    fixed:
      - unsafe: 'context = ssl._create_unverified_context()'
        fixed: 'context = ssl.create_default_context()'
links:
  - https://requests.readthedocs.io/en/latest/user/advanced/#ssl-cert-verification
  - https://docs.python.org/3/library/ssl.html#security-considerations
---

## Risk
The connection is encrypted, but it could be with anyone. Somebody on the
network can pretend to be the other server, and read or change everything,
including passwords.

## Fix
1. Remove `verify=False`. If the certificate is out of date, renew it.
2. If the other server uses your company's own certificate, trust only that one:
   `requests.get(url, verify="company-ca.pem")`
3. With the `ssl` module, use `ssl.create_default_context(cafile="company-ca.pem")`
