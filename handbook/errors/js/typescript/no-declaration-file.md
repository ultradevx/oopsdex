---
title: TypeScript can't find type declarations for this package
match: 'Could not find a declaration file for module ''[^'']+'''
example: 'a.ts(1,15): error TS7016: Could not find a declaration file for module ''lodash''.'
links: https://www.typescriptlang.org/docs/handbook/2/type-declarations.html
---

## Cause
The package is written in JavaScript and doesn't ship `.d.ts` type definitions for
TypeScript. With `strict` enabled, TypeScript refuses to guess the types as `any`.

## Fix
1. Install the community types package if one exists:
   `npm install --save-dev @types/lodash`
2. If no `@types` package exists, add a `types.d.ts` file in your project with:
   `declare module "the-package";`
   Everything from that package will then have the `any` type.
3. Don't turn off `strict` or `noImplicitAny` in `tsconfig.json`. That hides real type
   mistakes across the whole project.
