---
title: An apt repository has nothing for your version of Linux
match: 'The repository .+ (does not have|no longer has) a Release file'
example:
  - 'E: The repository ''http://packages.example.com noble Release'' does not have a Release file.'
  - 'E: The repository ''http://packages.example.com stable Release'' no longer has a Release file.'
links:
  - https://manpages.ubuntu.com/manpages/noble/man8/apt-secure.8.html
  - https://manpages.ubuntu.com/manpages/noble/man1/add-apt-repository.1.html
---

## Cause
The word before `Release`, like `noble`, is the version. The server has no folder for it.
Often it is a PPA that wasn't made for your new Ubuntu, a wrong word in the line, or an
Ubuntu that is so old that it moved to another server.

## Fix
1. Find the file with this address. The name of your version is in the second line:
   ```sh
   grep -rn packages.example.com /etc/apt/sources.list /etc/apt/sources.list.d/
   . /etc/os-release; echo "${UBUNTU_CODENAME:-$VERSION_CODENAME}"
   ```
   On Linux Mint, this gives the name of the Ubuntu below it, which is the right one.
2. See on the page of the repository which versions it has. Some use one word for all,
   like `stable`. Correct it in the file, then run `sudo apt update`.
3. Is there nothing for your version? Remove the repository. For a PPA:
   `sudo add-apt-repository --remove ppa:example/ppa`
   For others, delete their file in `/etc/apt/sources.list.d/`.
4. Is it Ubuntu itself, like `mantic`? It is too old. Change `archive.ubuntu.com` and
   `security.ubuntu.com` in the file to `old-releases.ubuntu.com`. An old Debian, like
   `stretch`, is on `archive.debian.org`. Then upgrade soon, because an old system gets
   no security updates.

Don't take the word of another version only to make the error go away. Its packages can
break your system.
