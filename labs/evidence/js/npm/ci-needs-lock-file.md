# npm ci needs a package-lock.json

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# The lock file is only missing in Git, so everything works on the computer of the developer.
echo node_modules >.gitignore
git init --quiet
git add . ':!package-lock.json'
git commit --quiet -m 'Open the shop'
````

## 2. Run the app
````sh
# Like a CI service: get the project from Git, and install it.
rm -rf ci
git clone --quiet . ci
cd ci
npm ci
````

It fails with the real error:
````text
npm error code EUSAGE
npm error
npm error The `npm ci` command can only install with an existing package-lock.json or
npm error npm-shrinkwrap.json with lockfileVersion >= 1. Run an install with npm@5 or
npm error later to generate a package-lock.json file, then try again.
npm error
npm error Clean install a project
npm error
npm error Usage:
npm error npm ci
npm error
npm error Options:
npm error [--install-strategy <hoisted|nested|shallow|linked>] [--legacy-bundling]
… (73 more lines) …
npm error
npm error   --include-workspace-root
npm error     Include the workspace root when workspaces are enabled for a command.
npm error
npm error   --install-links
npm error     When set file: protocol dependencies will be packed and installed as
npm error
npm error
npm error aliases: clean-install, ic, install-clean, isntall-clean
npm error
npm error Run "npm help ci" for more info
npm error A complete log of this run can be found in: ~/.npm/_logs/2026-12-30T18_39_43_831Z-debug-0.log
````

## 3. What Oopsdex says
````text
❌ npm ci needs a package-lock.json
   can only install with an existing package-lock.json or
````

## 4. Step 1 of the fix

> 1. Create the file with `npm install`, then commit `package-lock.json`.

````sh
npm install
git add package-lock.json
git commit -m 'Add the lock file'
````

Ran with Node.js 26.15.1, npm 11.21.3.
The error is gone:
````text
added 152 packages, and audited 153 packages in 2s
42 packages are looking for funding
  run `npm fund` for details
found 0 vulnerabilities
npm warn install-scripts 1 package has install scripts not yet covered by allowScripts:
npm warn install-scripts   esbuild@0.28.2 (postinstall: node install.js)
npm warn install-scripts
npm warn install-scripts Run `npm install-scripts ls` to review, or `npm install-scripts approve <pkg>` to allow.
````
