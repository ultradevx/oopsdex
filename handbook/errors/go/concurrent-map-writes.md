---
title: Two goroutines use the same map at once
match: 'fatal error: concurrent map (?:writes|read and map write|iteration and map write)'
example:
  - 'fatal error: concurrent map writes'
  - 'fatal error: concurrent map read and map write'
links:
  - https://go.dev/blog/maps#concurrency
  - https://go.dev/doc/articles/race_detector
---

## Cause
A map in Go isn't made for several goroutines. One wrote to it while another one read or
wrote. In a web server, each request is its own goroutine.

## Fix
1. Find the place. The lines below show where the goroutines were. This tells you more:
   `go run -race .` or `go test -race ./...`
2. Put a lock next to the map, and use it everywhere, for reading too:
   ```go
   type Cart struct {
       mu    sync.Mutex
       items map[string]int
   }

   func (c *Cart) Add(name string) {
       c.mu.Lock()
       defer c.mu.Unlock()
       c.items[name]++
   }
   ```
   The `*` before `Cart` matters. Without it, each call gets its own copy of the lock.
3. If many read and only few write, `sync.RWMutex` is faster. Read with `RLock()`.
4. `sync.Map` works without a lock of your own. It's good for a cache where keys are
   written once and read often.
5. Or don't share it. Let one goroutine have the map, and send it the values over a
   channel.

`recover()` doesn't help here. Go always ends the program, because the map may be broken.
It also doesn't happen each time, so one run without the error proves nothing.
