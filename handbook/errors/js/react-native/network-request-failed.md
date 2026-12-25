---
title: The phone can't reach the server
match: 'TypeError: Network request failed'
example: 'TypeError: Network request failed'
links: https://reactnative.dev/docs/network
---

## Cause
The app got no answer at all, so there is no status code either. Most often, the address
says `localhost`. On a phone, that is the phone itself, and not your computer.

## Fix
1. Use the right address for your computer. In the Android emulator, it's `10.0.2.2`:
   `fetch("http://10.0.2.2:3000/users")`
   On a real phone, use the address of your computer in the same Wi-Fi, for example
   `http://192.168.1.10:3000`.
2. Open the same address in the browser of the phone. If it doesn't load there either,
   check that the server runs, and that a firewall or a VPN doesn't block it.
3. Phones block `http://` by default. Use `https://` on the real server. For development,
   allow `http://` only for this one address.
4. With `https://`, check that the certificate is valid and not too old.
5. A phone can be offline at any time. Catch the error, and show a button to try again.
