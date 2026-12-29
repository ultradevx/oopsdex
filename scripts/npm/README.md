# Oopsdex on npm

`npx oopsdex` starts Oopsdex without installing it first. There is one package for each system,
with exactly the program of the release, and the package `oopsdex` starts the right one.

- `build.js` makes the packages, and `start.js` is the start of `oopsdex`.
- `package-readme.md` is what people see on npm.
- `npm.test.js` installs the packages like a user does: `node --test scripts/npm/npm.test.js`
- `publish.sh` and [npm.yml](../../.github/workflows/npm.yml) publish them after each release.

## The settings, once

A package must exist before npm lets a workflow publish it. So the first time needs a token:

1. On npm, make a granular access token that can read and write all packages, skips the second
   step of the login (bypass 2FA), and ends after 7 days.
2. Save it in this repo as the secret `NPM_TOKEN`: Settings > Secrets and variables > Actions.
3. Start [the workflow npm](https://github.com/ultradevx/oopsdex/actions/workflows/npm.yml) with
   the newest version.

From then on it works without a token. Tell npm once that `npm.yml` of this repo may publish.
This needs npm 11.15 or newer, and works in PowerShell and in bash after `npm login`:

```sh
npm trust github oopsdex --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-linux-x64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-linux-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-darwin-x64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-darwin-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-windows-x64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
npm trust github oopsdex-windows-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-publish --yes
```

Then delete the token on npm, and the secret here.
