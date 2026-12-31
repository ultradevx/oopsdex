---
title: What to do after a malicious package ran
links:
  - https://docs.github.com/en/code-security/tutorials/secure-your-organization/supply-chain-compromise
  - https://www.cisa.gov/news-events/alerts/2025/09/23/widespread-supply-chain-compromise-impacting-npm-ecosystem
  - https://www.akamai.com/blog/security-research/2026/may/mini-shai-hulud-worm-returns-goes-public
---

## Why it matters
Such a package looks for keys and tokens as soon as it is installed. With them, attackers can change your code and publish in your name. Deleting the package doesn't undo that.

## Steps
1. **Turn this computer off.** Do this before you delete any token. Some of this malware deletes all your files when its stolen token stops working. If it is a build server, stop it too.
   [Akamai: malware that waits for this](https://www.akamai.com/blog/security-research/2026/may/mini-shai-hulud-worm-returns-goes-public)
2. **Take another device.** Do the next steps on a computer that never installed this package.
3. **Delete your npm tokens.** Log in to npmjs.com, open Access Tokens, and delete all of them. It can take some time until each one stops working. Do the same at PyPI and other places where you publish.
   [npm: delete tokens](https://docs.npmjs.com/revoking-access-tokens/)
4. **Delete your GitHub tokens and keys.** In the settings of GitHub, delete your tokens and SSH keys, and end the sessions that you don't know. Then make new ones.
   [GitHub: tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)
5. **Replace the keys of your cloud.** Make new keys for AWS, Google Cloud, Azure and your databases, and turn the old ones off. Also replace all secrets of your build server, and everything that was in a .env file.
   [AWS: when keys are stolen](https://repost.aws/knowledge-center/potential-account-compromise)
6. **Look for changes that aren't yours.** Look for new repositories, new workflows in .github/workflows, new SSH keys, and versions of your packages that you didn't publish.
   [GitHub: after such an attack](https://docs.github.com/en/code-security/tutorials/secure-your-organization/supply-chain-compromise)
7. **Warn the others.** Tell your team and the people who use your packages. If a bad version of your package is out there, tell npm or PyPI too.
8. **Install this computer again.** Such malware can run again at the next start, and delete your files then. So start the computer from a USB stick with another system, copy your files without node_modules, and then install the system again.
9. **Go back to a good version.** Put a version from before the attack in your project, and commit the lock file. With this, npm no longer runs scripts of packages while it installs them:
   ```sh
   npm config set ignore-scripts true
   ```
