# Oopsdex on npm

`npx oopsdex` starts Oopsdex without installing it first. There is one package for each system,
with exactly the program of the release, and the package `oopsdex` starts the right one.

- `build.js` makes the packages, and `start.js` is the start of `oopsdex`.
- `package-readme.md` is what people see on npm.
- `npm.test.js` installs the packages like a user does: `node --test scripts/npm/npm.test.js`
- `DISCLOSURE` says why a scanner can take Oopsdex for malware, and what it really does.
- `publish.sh` and [npm.yml](../../.github/workflows/npm.yml) hand them to npm after each release.

## After each release: say yes

The program contains the names and patterns of malware, and in December 2026 npm took it for malware itself. So the
packages say that they are a security tool, with `contentPolicy` and the file `DISCLOSURE`. That is a
[rule of npm](https://docs.npmjs.com/policies/dual-use), and both must stay in every later version.

Such a package may not go online directly from a workflow. It [waits on npm](https://docs.npmjs.com/staged-publishing)
until one of us says yes:

1. Sign in on [npmjs.com](https://www.npmjs.com), and open the tab **Staged Packages** in the settings of your account.
2. Say yes to the packages of the systems first, and to `oopsdex` last: it needs the others.

Until then, `npx oopsdex` starts the version before.

## The settings, once

Without a token, npm only takes packages from a workflow that it knows. This needs npm 11.15 or newer, and works in
PowerShell and in bash after `npm login`. It allows `npm.yml` only to hand over a package, not to publish it:

```sh
npm trust github oopsdex --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-linux-x64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-linux-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-darwin-x64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-darwin-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-windows-x64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
npm trust github oopsdex-windows-arm64 --repo ultradevx/oopsdex --file npm.yml --allow-stage-publish --yes
```

Then delete the token on npm, and the secret `NPM_TOKEN` of this repo: Settings > Secrets and variables > Actions. With
that secret, `publish.sh` uses the token.
