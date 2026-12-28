---
title: Git says the repository was not found
match:
  - 'remote: Repository not found'
  - 'fatal: repository ''[^'']+'' not found'
example:
  - 'remote: Repository not found.'
  - 'fatal: repository ''https://github.com/your-name/shop.git/'' not found'
links: https://docs.github.com/en/repositories/creating-and-managing-repositories/troubleshooting-cloning-errors
---

## Cause
The address has a typo, or the repository is private and you are signed in with an account
that can't see it. GitHub shows the same message for both.

## Fix
1. Look at the address: `git remote -v`
2. Correct it: `git remote set-url origin https://github.com/OWNER/REPO.git`
3. For a private repository, check that your account was invited.
4. With two accounts, name the right one: `https://USERNAME@github.com/OWNER/REPO.git`
