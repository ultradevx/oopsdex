# npm isn't allowed to write to a folder

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
write price-tag/package.json <<'E'
{ "name": "price-tag", "version": "1.0.0", "bin": "price-tag.js" }
E
write price-tag/price-tag.js <<'E'
#!/usr/bin/env node
console.log('Shoes: 50');
E
mkdir home
touch ~/.bashrc
# A folder that this user can't write to, like /usr/local/lib.
mkdir system
chmod a-w system
npm config set prefix "$PWD/system"
echo 'npm install -g ./price-tag && price-tag' >prices.sh
````

## 2. Run the app
````sh
source ~/.bashrc
bash prices.sh
````

It fails with the real error:
````text
npm error code EACCES
npm error syscall mkdir
npm error path /app/system/lib
npm error errno -13
npm error Error: EACCES: permission denied, mkdir '/app/system/lib'
npm error     at async mkdir (node:internal/fs/promises:1728:10)
npm error     at async Arborist.reify (/labs/node26/lib/node_modules/npm/node_modules/@npmcli/arborist/lib/arborist/reify.js:113:7)
npm error     at async Install.exec (/labs/node26/lib/node_modules/npm/lib/commands/install.js:158:5)
npm error     at async Npm.exec (/labs/node26/lib/node_modules/npm/lib/npm.js:193:9)
npm error     at async module.exports (/labs/node26/lib/node_modules/npm/lib/cli/entry.js:67:5) {
npm error   errno: -13,
npm error   code: 'EACCES',
npm error   syscall: 'mkdir',
npm error   path: '/app/system/lib'
npm error }
npm error
npm error The operation was rejected by your operating system.
npm error It is likely you do not have the permissions to access this file as the current user
npm error
npm error If you believe this might be a permissions issue, please double-check the permissions of the file and its containing directories, or try running the command again as root/Administrator.
npm error A complete log of this run can be found in: /app/home/.npm/_logs/2026-12-30T18_43_33_843Z-debug-0.log
````

## 3. What Oopsdex says
````text
❌ npm isn't allowed to write to a folder
   npm error code EACCES
````

## 4. Step 1 of the fix

> 1. Often you don't need `-g`. Run the tool once with `npx <package>`, or install it in
>    the project: `npm install --save-dev <package>`

````sh
echo 'npm install --save-dev ./price-tag && npx price-tag' >prices.sh
````

Ran with Node.js 26.15.1, npm 11.21.3.
The error is gone:
````text
added 1 package, and audited 155 packages in 492ms
42 packages are looking for funding
  run `npm fund` for details
found 0 vulnerabilities
npm warn install-scripts 1 package has install scripts not yet covered by allowScripts:
npm warn install-scripts   esbuild@0.28.2 (postinstall: node install.js)
npm warn install-scripts
npm warn install-scripts Run `npm install-scripts ls` to review, or `npm install-scripts approve <pkg>` to allow.
Shoes: 50
````

## 5. Step 2 of the fix

> 2. For `-g`, use a folder of your own:
>    ```sh
>    npm config set prefix ~/.npm-global
>    export PATH="$HOME/.npm-global/bin:$PATH"
>    ```
>    Put the second line in `~/.zshrc` or `~/.bashrc` too. Installing Node.js with a
>    version manager like nvm also solves it.

````sh
npm config set prefix ~/.npm-global
echo 'export PATH="$HOME/.npm-global/bin:$PATH"' >>~/.bashrc
````

Ran with Node.js 26.15.1, npm 11.21.3.
The error is gone:
````text
added 1 package in 249ms
Shoes: 50
````
