---
title: Solidity does not know a name you use
match: 'DeclarationError: Undeclared identifier'
example: 'DeclarationError: Undeclared identifier.'
links: https://docs.soliditylang.org/en/latest/control-structures.html
---

## Cause
The name doesn't exist in this place: a typo, a missing `import`, or a variable that was
declared in another function.

## Fix
1. Check the spelling, including capital letters.
2. For a contract or library from another file, add the `import` line.
3. Declare the variable in the function, or as a state variable of the contract.
