---
title: A stranger wants to give you a lot of money
strong: yes
match:
  - '\b\d+([.,]\d+)? ?(million|billion)\b[^!?\n]{0,120}\b(you|honest|trust|person|partner|donate|donation|receive)\b'
  - '\b(donate|donation|give|share|transfer|receive|keep)\b[^!?\n]{0,60}\b\d+([.,]\d+)? ?(million|billion)\b'
  - '\bi am (a|mrs?\.?|ms\.?|sgt\.?|barrister|prince(ss)?)\b[^!?\n]{0,60}\b(widow|cancer|soldier|army|dying|inherit)'
  - '\b(left|leaves) you\b[^!?\n]{0,20}\d'
scam:
  - 'I have a box with 3 million dollars and need an honest person.'
  - 'I want to donate my 2.5 million to you.'
  - 'I am Mrs. Grace, a widow with cancer.'
  - 'Your uncle left you 1.2 million pounds.'
fine:
  - 'The city has 2 million people.'
  - 'My uncle was a soldier.'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
Nobody gives millions to somebody they don't know. At the end, you pay.
