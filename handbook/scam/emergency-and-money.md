---
title: It tells you about an emergency, and wants money
strong: yes
match:
  - '\b(accident|operation|surgery|arrested|jail|prison|kidnapped|hospital|stuck|stranded|robbed|stole my)\b[^\n]{0,140}\b(send|lend|pay|transfer|loan|need|help me with)\b[^.!?\n]{0,25}(\d|\bmoney\b)'
  - '\b(need|send|lend)\b[^.!?\n]{0,20}\d[^.!?\n]{0,30}\b(visa|plane ticket|flight|ticket|passport)\b'
scam:
  - 'Your child was in an accident. Send 2000 dollars now.'
  - 'I''m stuck in Turkey, they stole my phone. Could you lend me 600 euros?'
  - 'I need 800 for the visa and the plane ticket.'
fine:
  - 'Mum is in the hospital, but she is fine. Visiting is from 3 to 6.'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
The story makes you afraid, so that you pay before you think. With a real emergency, you can always call first.

## Check it like this
Call this person, and talk. Use the number that you had before.
