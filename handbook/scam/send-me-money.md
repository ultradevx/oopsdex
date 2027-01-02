---
title: It wants money from you fast
match:
  - '\b(can|could|please|need you to|would) (you )?(please )?(send|lend|transfer|loan|pay) (me|us|him|her|for me)\b[^.!?\n]{0,40}(\$|€|£|\d|\bmoney\b)'
  - '\b(need|send|lend)\b[^.!?\n]{0,20}\bmoney\b[^.!?\n]{0,40}\b(urgent|urgently|today|now|emergency|hospital|stuck)\b'
  - '\b(stuck|stranded|hospital|accident|arrested)\b[^!?\n]{0,80}\b(send|need|transfer)\b[^.!?\n]{0,20}\b(money|\d+)\b'
scam:
  - 'Can you send me 200 dollars today?'
  - 'I am stuck at the airport and need money.'
  - 'I need money today.'
fine:
  - 'I sent you the pictures.'
  - 'How much money do you have?'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
Also if the name and the picture are right: an account can be stolen.

## Check it like this
Call this person, and talk. Use the number that you had before.
