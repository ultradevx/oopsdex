---
title: Go tried to use a nil pointer
match: 'runtime error: invalid memory address or nil pointer dereference'
example:
  - 'panic: runtime error: invalid memory address or nil pointer dereference'
  - 'http: panic serving 127.0.0.1:48484: runtime error: invalid memory address or nil pointer dereference'
links: https://go.dev/ref/spec#The_zero_value
---

## Cause
A pointer, interface, or struct field was `nil`, and the code tried to read a
field or call a method on it. Common sources are an uninitialized struct pointer,
a missing `err != nil` check, or an HTTP response body used after an error.

## Fix
1. Check that the value is not `nil` before using it:
   ```go
   if user == nil {
       return errors.New("user is missing")
   }
   fmt.Println(user.Name)
   ```
2. Always check `if err != nil` before using the other return values from a
   function, because they are often `nil` when `err` is set.
3. Initialize pointers with `&MyStruct{...}` or `new(MyStruct)` before passing
   them to functions or reading their fields.
