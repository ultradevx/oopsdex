---
title: Angular inject() is called outside an injection context
match: 'NG0203:.*inject\(\).*must be called from an injection context'
example: 'NG0203: The `InjectionToken example` token injection failed. `inject()` function must be called from an injection context such as a constructor, a factory function, a field initializer, or a function used with `runInInjectionContext`. Find more at https://v21.angular.dev/errors/NG0203'
links:
  - https://angular.dev/errors/NG0203
  - https://angular.dev/guide/di/dependency-injection-context
---

## Cause
Angular's `inject()` needs an active injection context so it knows which injector
to use. Calling it later in `ngOnInit`, an event handler or an async callback
often runs outside that context.

## Fix
1. In an Angular-created component or service, inject the dependency in a field
   initializer or constructor, then reuse it in later methods:
   ```ts
   import { Component, inject, Injector } from '@angular/core';

   @Component({ selector: 'app-example', template: '' })
   export class ExampleComponent {
     private readonly injector = inject(Injector);

     ngOnInit() {
       console.log(this.injector);
     }
   }
   ```
   Use the same pattern for your own service rather than injecting it in a hook.
2. If a helper genuinely needs a context, pass an injector that was captured
   inside a valid context and use `runInInjectionContext`:
   ```ts
   import { inject, Injector, runInInjectionContext } from '@angular/core';

   function getInjector(injector: Injector) {
     return runInInjectionContext(injector, () => inject(Injector));
   }
   ```
3. Keep calls inside that function synchronous. A call after an `await` or
   inside a later callback is not in the context; capture the dependency first.
