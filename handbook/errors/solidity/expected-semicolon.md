---
title: Solidity expects a missing semicolon
match: 'ParserError: Expected '';'' but got'
example: 'ParserError: Expected '';'' but got ''}'''
links: https://docs.soliditylang.org/en/latest/grammar.html
---

## Cause
A statement doesn't end with `;`. The compiler only notices at the next symbol, so the
line it shows is often after the real mistake.

## Fix
1. Look at the line above the one in the message and add `;` at its end.
2. Check `return`, assignments, `emit` and state variables, which all need one.
3. Compile again: `npx hardhat compile` or `forge build`
