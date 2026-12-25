---
title: Something failed in async code, and nobody caught it
match:
  - 'Unhandled promise rejection\. This error originated'
  - 'UnhandledPromiseRejection: This error originated'
  - 'ERR_UNHANDLED_REJECTION'
example:
  - '(node:4242) UnhandledPromiseRejectionWarning: Unhandled promise rejection. This error originated either by'
  - '[UnhandledPromiseRejection: This error originated either by throwing inside of an async function'
  - 'code: ''ERR_UNHANDLED_REJECTION'''
links:
  - https://nodejs.org/api/process.html#event-unhandledrejection
  - https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Async_JS/Promises
---

## Cause
An `async` function or a promise failed, and no code catches that. Since Node.js 15, the
whole program stops then. Older versions only show this warning and go on.

## Fix
1. Look for the real error first. It is in the lines around this one, or after
   `The promise rejected with the reason`.
2. Write `await` in front of the call, inside of `try`. Without `await`, `catch` finds
   nothing:
   ```js
   try {
     await saveOrder(order);
   } catch (error) {
     console.error("Could not save the order:", error);
   }
   ```
3. If you don't want to wait for it, use `.catch`: `sendMail(user).catch(console.error);`
4. `forEach` doesn't wait for `async` functions, so a `try` around it catches nothing.
   Use a normal loop: `for (const order of orders) { await saveOrder(order); }`
5. If there is only `#<Object>` or a text instead of an error, throw real errors. They say
   where they come from: `throw new Error("No data")`

Don't use `--unhandled-rejections=warn` to make it quiet. The program then goes on,
although something is broken.
