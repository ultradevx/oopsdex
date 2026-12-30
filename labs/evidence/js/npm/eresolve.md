# npm packages need different versions of the same package

Tested on 2026-12-30 with Node.js 26.15.1, npm 11.21.3, express 5.3.0, react 19.3.1, react-dom 19.3.1, @electric-sql/pglite 0.6.4, webpack 5.114.5, z3-solver 5.5.0, typescript 7.1.2.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. Cause the error
````sh
# react-dom 18 needs react 18, but the project has react 19.
npm pkg set dependencies.react=^19.0.0 dependencies.react-dom=^18.0.0
````

## 2. Run the app
````sh
npm install
````

It fails with the real error:
````text
npm error code ERESOLVE
npm error ERESOLVE unable to resolve dependency tree
npm error
npm error While resolving: app@1.0.0
npm error Found: react@19.3.1
npm error node_modules/react
npm error   react@"^19.0.0" from the root project
npm error
npm error Could not resolve dependency:
npm error peer react@"^18.3.1" from react-dom@18.3.1
npm error node_modules/react-dom
npm error   react-dom@"^18.0.0" from the root project
npm error
npm error Fix the upstream dependency conflict, or retry this command with --force or --legacy-peer-deps to accept an incorrect (and potentially broken) dependency resolution.
npm error
npm error
npm error For a full report see:
npm error ~/.npm/_logs/2026-12-30T18_31_32_650Z-eresolve-report.txt
npm error A complete log of this run can be found in: ~/.npm/_logs/2026-12-30T18_31_32_650Z-debug-0.log
````

## 3. What Oopsdex says
````text
❌ npm packages need different versions of the same package
   npm error code ERESOLVE
````

## 4. Step 2 of the fix

> 2. Install versions that belong together, for example:
>    `npm install react@19 react-dom@19`

````sh
npm install react@19 react-dom@19
````

Ran with Node.js 26.15.1, npm 11.21.3, react 19.3.1, react-dom 19.3.1.
The error is gone:
````text
up to date, audited 153 packages in 649ms
42 packages are looking for funding
  run `npm fund` for details
found 0 vulnerabilities
npm warn install-scripts 1 package has install scripts not yet covered by allowScripts:
npm warn install-scripts   esbuild@0.28.2 (postinstall: node install.js)
npm warn install-scripts
npm warn install-scripts Run `npm install-scripts ls` to review, or `npm install-scripts approve <pkg>` to allow.
````

## 5. Step 3 of the fix

> 3. If a package doesn't support your version yet, look for a newer release:
>    `npm view PACKAGE peerDependencies`

````sh
# react-dom 18 doesn't support react 19. The newest release does.
npm view react-dom peerDependencies
npm install react-dom@latest
````

Ran with Node.js 26.15.1, npm 11.21.3, react 19.3.1, react-dom 19.3.1.
The error is gone:
````text
up to date, audited 153 packages in 712ms
42 packages are looking for funding
  run `npm fund` for details
found 0 vulnerabilities
npm warn install-scripts 1 package has install scripts not yet covered by allowScripts:
npm warn install-scripts   esbuild@0.28.2 (postinstall: node install.js)
npm warn install-scripts
npm warn install-scripts Run `npm install-scripts ls` to review, or `npm install-scripts approve <pkg>` to allow.
````
