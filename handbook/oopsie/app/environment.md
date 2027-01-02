---
title: What are my environment variables?
asks:
  - 'show my environment variables'
  - 'open environment variables'
  - 'open my env vars'
  - 'edit the env variables'
  - 'where do I set an environment variable'
  - 'add something to my path'
do:
  - env-show
  - env-open
---
## Answer
They are small settings that every program on your computer can read, like `PATH`. On Windows, press the Windows key, type "environment variables", and open "Edit environment variables for your account". On Linux and macOS, `printenv` in the terminal shows them.

Don't keep passwords or keys in them for good: each program that you start can read them.

## In the app
I can show them to you here, and hide what looks like a secret. On Windows, I can also open the window where you change them.

Each of the two asks for your permission first.
