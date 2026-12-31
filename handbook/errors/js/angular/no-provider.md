---
title: Angular doesn't know where to get this service
match:
  - 'NullInjectorError: No provider for '
  - 'NG0201: No provider found for '
example:
  - 'NullInjectorError: No provider for HttpClient!'
  - 'NG0201: No provider found for `Cart`. Source: Environment Injector. Find more at https://v22.angular.dev/errors/NG0201'
links:
  - https://angular.dev/errors/NG0201
  - https://angular.dev/guide/http/setup
---

## Cause
A component or service asks for something with `inject()` or in its constructor, but
nobody provides it. The name in the message is what is missing.

## Fix
1. For `HttpClient`, add this to `app.config.ts`. Angular 22 has it already:
   ```ts
   import { provideHttpClient } from '@angular/common/http';

   export const appConfig: ApplicationConfig = {
     providers: [provideHttpClient()],
   };
   ```
   In older apps with an `AppModule`, add `HttpClientModule` to its `imports`.
2. For your own service, write this above the class. Then the whole app can use it:
   `@Injectable({ providedIn: 'root' })`
3. For an `InjectionToken`, give it a value in `providers`:
   `{ provide: API_URL, useValue: 'https://api.example.com' }`
4. If it's only in a test, add it there:
   `TestBed.configureTestingModule({ providers: [Cart] })`
