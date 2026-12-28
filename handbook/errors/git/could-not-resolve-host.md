---
title: Git can't find the server's address
match: 'fatal: unable to access ''[^'']+'': Could not resolve host'
example: 'fatal: unable to access ''https://github.com/your-name/shop.git/'': Could not resolve host: github.com'
links: https://git-scm.com/docs/git-config#Documentation/git-config.txt-httpproxy
---

## Cause
Your computer couldn't turn the server's name into an address. The problem is the internet
connection, the VPN, a proxy or the DNS, not your repository.

## Fix
1. Check that `https://github.com` opens in a browser. Turn a VPN off or on and retry.
2. Check the address for typos: `git remote -v`
3. Look for an old proxy setting: `git config --global --get http.proxy`
4. If you don't use a proxy, remove it: `git config --global --unset http.proxy`
