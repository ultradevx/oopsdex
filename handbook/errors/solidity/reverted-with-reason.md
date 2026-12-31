---
title: A smart contract refused the transaction (reverted)
match:
  - 'reverted with (reason string|(an unrecognized )?custom error)'
  - 'VM Exception while processing transaction: revert\b'
  - 'execution reverted: \S'
example:
  - 'Error: VM Exception while processing transaction: reverted with reason string ''Not owner'''
  - 'Error: VM Exception while processing transaction: reverted with custom error ''NotEnough(0, 7)'''
  - 'ProviderError: VM Exception while processing transaction: revert Not owner'
  - 'Error: execution reverted: "Not owner"'
links: https://docs.soliditylang.org/en/latest/control-structures.html
---

## Cause
A `require` or `revert` in the contract stopped the transaction. The text at the end is
the reason that the contract gives. The contract didn't change anything.

## Fix
1. Search for the text in the contract. The condition next to it says what is missing.
   With Hardhat, the first line below the error has the file and the line.
2. If the text is like "Not owner", the wrong account sends the transaction. Use the
   right one:
   ```js
   await shop.connect(owner).setPrice(5);
   ```
3. If the function wants ETH, send the amount along:
   ```js
   await shop.buy({ value: ethers.parseEther("0.01") });
   ```
4. In a Hardhat test that checks exactly this, expect the error:
   ```js
   await expect(shop.connect(ann).setPrice(5)).to.be.revertedWith("Not owner");
   ```
   For a custom error, use `revertedWithCustomError(shop, "NotEnough")`.

Don't just delete the `require`. It protects the contract, for example so that only the
owner can change the price.
