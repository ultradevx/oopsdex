---
title: This map was never made
match: 'panic: assignment to entry in nil map'
example: 'panic: assignment to entry in nil map'
links:
  - https://go.dev/blog/maps
  - https://go.dev/doc/effective_go#maps
---

## Cause
`var prices map[string]int` only says that there will be a map. It is still `nil`. You can
read from it, and it looks empty. But writing to it stops the program.

## Fix
1. Go to the first line below the message that is in your own code.
2. Make the map before you write to it:
   `prices := make(map[string]int)`
   Or with values: `prices := map[string]int{"apple": 2}`
3. If it's in a struct, `Cart{}` doesn't make it. Do it when you make the struct:
   ```go
   func NewCart() *Cart {
       return &Cart{items: make(map[string]int)}
   }
   ```
4. If it's a map in a map, each inner one must be made too:
   ```go
   if groups[city] == nil {
       groups[city] = make(map[string]int)
   }
   groups[city][name] = 1
   ```
5. If you made it and it's still `nil`, look for `:=` inside of an `if` or a function.
   This makes a new variable, and the one outside stays empty. Use `=` there.
