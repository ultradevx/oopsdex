---
title: It wants gift cards
strong: yes
match:
  - '\b(buy|get|purchase|send|scratch|pick up)\b[^.!?\n]{0,50}\b(gift ?cards?|(steam|itunes|apple|google play|amazon|razer|xbox) cards?)\b'
  - '\bgift ?cards?\b[^.!?\n]{0,60}\b(codes?|scratch|photo|picture|pay)\b'
  - '\b(pay|paid|fine|bill|tax)\b[^.!?\n]{0,40}\bgift ?cards?\b'
scam:
  - 'Can you buy 5 Steam cards and send me the codes?'
  - 'Scratch the gift cards and send a photo.'
  - 'Pay the fine with gift cards.'
fine:
  - 'She got a gift card for her birthday.'
  - 'Thank you for the gift card!'
links:
  - https://consumer.ftc.gov/articles/avoiding-and-reporting-gift-card-scams
---

## Why
Whoever has the code of a gift card has the money, and nobody can take it back. So only criminals want to be paid like this.
