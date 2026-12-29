---
title: Invalid arithmetic expression
match: 'an error occurred when evaluating an arithmetic expression'
example: '** exception error: an error occurred when evaluating an arithmetic expression'
links: https://www.erlang.org/doc/system/expressions.html
---

## Cause
This error occurs when an arithmetic operation receives an invalid
operand. For example, Erlang cannot add an atom to an integer.

## Fix
1. Check that operands are numbers before performing arithmetic operations.
2. Convert numeric strings using `list_to_integer/1` or `list_to_float/1`. For example: `list_to_integer("10") + 10`.
3. Check that the divisor is not zero before division.
