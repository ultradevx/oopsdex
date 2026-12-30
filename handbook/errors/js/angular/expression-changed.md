---
title: A value changed while Angular was showing it
match: 'ExpressionChangedAfterItHasBeenCheckedError'
example: 'ERROR Error: NG0100: ExpressionChangedAfterItHasBeenCheckedError: Expression has changed after it was checked. Previous value: ''false''. Current value: ''true''.'
links: https://angular.dev/errors/NG0100
---

## Cause
Angular put a value on the page, looked at it a second time, and it was different. Often
`ngAfterViewInit` or a child component changed it, or a getter gives a new value each
time. Only development has this check. The finished app can show the old value.

## Fix
1. The message has the old and the new value. Search for the line that sets the new one.
2. If it's in `ngAfterViewInit`, set it in `ngOnInit` if you can. That is early enough.
3. Or make it a signal. Then Angular shows the new value by itself:
   ```ts
   loading = signal(false);

   ngAfterViewInit() {
     this.loading.set(true);
   }
   ```
   In the template, write `{{ loading() }}`.
4. Don't use `Math.random()` or `new Date()` in a getter or in the template. Save the
   value once in a field: `id = Math.random()`
5. If a child changes a value of its parent, do it before: load the value in the parent,
   and give it to the child as an input.
