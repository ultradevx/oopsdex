---
title: Angular doesn't know this element
match: 'NG8001: ''[^'']+'' is not a known element'
example:
  - 'error NG8001: ''app-header'' is not a known element:'
links:
  - https://angular.dev/errors/NG8001
  - https://angular.dev/guide/components
---

## Cause
The template uses a tag such as `<app-header>`, but the component that owns the template
doesn't import what defines it.

## Fix
1. Add the component to `imports` of the component whose template uses the tag:
   ```ts
   import { Component } from '@angular/core';
   import { Header } from './header';

   @Component({
     selector: 'app-root',
     imports: [Header],
     template: '<app-header></app-header>',
   })
   export class App {}
   ```
2. Compare the tag with the `selector` of that component. They must be spelled the same.
3. If the component is declared in an `NgModule`, the module has to export it, and you
   import the module.
4. If it is a Web Component that Angular doesn't know, add `CUSTOM_ELEMENTS_SCHEMA` to
   `schemas`. Don't do this for your own components: it only hides the mistake.
