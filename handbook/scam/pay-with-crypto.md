---
title: It wants crypto
strong: yes
match:
  - '\b(send|pay|transfer|deposit|buy)\b[^.!?\n]{0,50}\b(bitcoins?|btc|usdt|tether|ethereum|eth|crypto(currency)?|trc.?20)\b'
  - '\b(bitcoins?|btc|usdt|crypto)\b[^.!?\n]{0,30}\b(wallet|address)\b'
scam:
  - 'Send 500 dollars in Bitcoin to this address.'
  - 'Deposit 100 USDT to start.'
fine:
  - 'Bitcoin went up again today.'
  - 'The news says that crypto is down.'
links:
  - https://consumer.ftc.gov/articles/what-know-about-cryptocurrency-scams
---

## Why
A payment with crypto can never be taken back. That is why criminals love it.
