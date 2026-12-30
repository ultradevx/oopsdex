---
title: Git couldn't sign in to the server
match: 'fatal: Authentication failed for '''
example: 'fatal: Authentication failed for ''https://github.com/your-name/shop.git/'''
links:
  - https://docs.github.com/en/get-started/git-basics/about-remote-repositories
  - https://cli.github.com/manual/gh_auth_login
---

## Cause
The server didn't accept your name and password. GitHub no longer takes the password of
your account here. It wants a token. Often an old password or token is still saved too.

## Fix
1. For GitHub, the easiest way is its own tool, `gh`. It signs you in with the browser,
   and Git uses that from then on:
   `gh auth login`
   If you did this before, also run `gh auth setup-git`
2. Without `gh`, make a token on GitHub: Settings, Developer settings, Personal access
   tokens. When Git asks for the password, paste the token.
3. If Git doesn't ask at all, it uses an old saved password. Delete it, and try again:
   - Windows: open "Credential Manager", then "Windows Credentials", and remove
     `git:https://github.com`
   - Mac: open "Keychain Access", search for `github.com`, and delete it.
4. If it worked until now, the token may have expired. Make a new one.
5. Or use an SSH key, and change the address:
   `git remote set-url origin git@github.com:your-name/shop.git`

Never write the token into the address, like `https://TOKEN@github.com/...`. Git saves it
as plain text in `.git/config`, and it shows up in logs.
