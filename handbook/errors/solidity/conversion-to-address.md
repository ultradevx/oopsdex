---
title: Solidity can't convert this value to or from an address
match:
  - 'Explicit type conversion not allowed from "(uint|bytes)\d+" to "address( payable)?"'
  - 'Explicit type conversion not allowed from "address( payable)?" to "(uint|bytes)\d+"'
example:
  - 'TypeError: Explicit type conversion not allowed from "uint256" to "address".'
  - 'TypeError: Explicit type conversion not allowed from "address" to "uint256".'
links:
  - https://docs.soliditylang.org/en/latest/080-breaking-changes.html
  - https://docs.soliditylang.org/en/latest/types.html#address
---

## Cause
An address has 20 bytes, and a `uint256` or `bytes32` has 32. Since version 0.8, you
must convert it to the size of an address first, which is `uint160`.

## Fix
```solidity
address user = address(uint160(id));             // id is a uint256
address user = address(uint160(uint256(data)));  // data is a bytes32
uint256 id = uint256(uint160(user));             // user is an address
bytes32 data = bytes32(uint256(uint160(user)));  // user is an address
```

If `user` is an `address payable`, write `uint160(address(user))`.

`uint160(...)` silently cuts off what is too big, so another address can come out. If
the number comes from outside, check it first:

```solidity
require(id <= type(uint160).max, "Number is too big for an address");
```

For an address that can receive ETH, use `payable(user)`.
