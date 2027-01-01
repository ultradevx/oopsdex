---
title: It wants the secret words of your wallet
strong: yes
match:
  - '\b(seed|recovery|secret|backup|mnemonic) (phrase|words?)\b'
  - '\bprivate key\b'
  - '\b(12|24|twelve|twenty.four).{0,3}(secret |recovery |seed )?words\b'
  - '\b(connect|validate|verify|synchroni[sz]e|sync|rectify) (your |the )?(crypto |web3 )?wallet\b'
except:
  - '\b(never|don''?t|do not|not|nobody|no one|without)\b[^.!?\n]{0,50}\b(phrase|words|key)\b'
scam:
  - 'Enter your seed phrase to restore your wallet.'
  - 'Validate your wallet here to get the airdrop.'
  - 'Type the 12 secret words to continue.'
  - 'Write your private key into the form.'
fine:
  - 'Never share your seed phrase with anyone.'
  - 'I lost my wallet at the market.'
links:
  - https://consumer.ftc.gov/articles/what-know-about-cryptocurrency-scams
---

## Why
Who has these words has all your money. No helper and no company needs them.
