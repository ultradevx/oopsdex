---
title: It says that you won something
strong: yes
match:
  - '\byou(''ve| have)? (just )?(won|been (selected|chosen))\b'
  - '\b(claim|collect|receive) your (free )?(prize|reward|gift|winnings|bonus|iphone)\b'
  - '\b(lottery|jackpot|sweepstakes?)\b'
  - '\b(inheritance|next of kin|beneficiary)\b'
  - '\b(your (number|email|e-mail|name|account|phone)|you) (was|were|has been|have been|is|are) (randomly )?(selected|chosen|drawn|picked)\b'
  - '\b(lucky|grand) (winner|prize)\b'
  - '(?:^|[.!?\n] ?)win (a|an|one|\d)\b'
  - '\bpay only\b[^.!?\n]{0,30}\b(delivery|shipping)\b'
scam:
  - 'Congratulations, you have won a new iPhone!'
  - 'Claim your prize here.'
  - 'You are the beneficiary of 4.5 million dollars.'
  - 'You are in our lottery.'
  - 'Your number was selected in the draw.'
  - 'You are the lucky winner.'
  - 'Win a TV!'
  - 'Pay only 2 euros for the delivery.'
fine:
  - 'We won the game yesterday!'
  - 'Who won?'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
You can only win where you took part. They then want a fee, or your data.
