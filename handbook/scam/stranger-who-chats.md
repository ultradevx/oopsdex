---
title: A stranger begins to chat with you
match:
  - '\bwrong number\b[^\n]{0,80}\b(nice|where are you|friends?|chat|your name|kind)\b'
  - '\b(got|found|have) your (number|contact|profile)\b[^.!?\n]{0,30}\b(from|in|on|through)\b'
  - '\bi(''m| am) (a )?(crypto|forex|bitcoin) (trader|investor|expert|mentor)\b'
scam:
  - 'Oh sorry, wrong number! You seem nice, where are you from?'
  - 'I got your number from Lisa.'
  - 'I am a crypto trader.'
fine:
  - 'Sorry, you have the wrong number.'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
"Wrong number" is often no mistake. After some nice weeks, they want money, or tell you about an investment.
