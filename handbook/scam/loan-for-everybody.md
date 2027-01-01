---
title: It offers a loan without any check
match:
  - '\b(loan|credit)\b[^.!?\n]{0,40}\b(without|no) (any )?(credit )?(checks?|documents?|collateral|questions|guarantee)\b'
  - '\b(approved|qualify|eligible) for (a|an|your) [^.!?\n]{0,15}\b(loan|credit)\b'
scam:
  - 'We have a loan of 20,000 for you without any check.'
  - 'You are approved for a loan!'
fine:
  - 'I have a loan from my bank.'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
A real bank checks first if you can pay it back. Here, you pay a fee, and the loan never comes.
