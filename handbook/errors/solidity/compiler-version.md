---
title: The pragma line doesn't allow this compiler
match: 'Source file requires different compiler version'
example: 'ParserError: Source file requires different compiler version (current compiler is 0.8.24+commit.e11b9ed9.Linux.g++)'
links: https://docs.soliditylang.org/en/latest/layout-of-source-files.html
---

## Cause
The `pragma solidity` line allows other versions than the compiler that is running.

## Fix
1. Compare the pragma with the version in the message.
2. Set the compiler your code needs, in `hardhat.config` or in `foundry.toml` (`solc`).
3. Or change the pragma to a range you have tested, such as `>=0.8.0 <0.10.0`.
