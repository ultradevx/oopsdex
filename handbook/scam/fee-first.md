---
title: It wants a fee before you get something
match:
  - '\b(pay|send|transfer)\b[^.!?\n]{0,30}\b(small |processing |release |customs |transfer |activation |registration |delivery |handling |clearance |shipping )+(fee|charge|payment|costs?)\b'
  - '\b(processing|release|activation|registration|clearance|redelivery) fee\b'
  - '\bpay\b[^.!?\n]{0,50}\b(first|upfront|up front|in advance|beforehand)\b'
  - '\b(pay|send|transfer)\b[^.!?\n]{0,30}\bdeposit\b[^.!?\n]{0,15}\b(first|now|today|before|and)\b'
  - '\b(pay|send)\b[^.!?\n]{0,30}\bbefore (i|we) (start|begin|send|come|can)\b'
  - '\b(owner|landlord|i)( is| am|''m) (now |currently )?(abroad|overseas|out of the country|in another country)\b[^\n]{0,120}\b(deposit|pay|keys?|courier)\b'
  - '\b(buy|pay for|purchase)\b[^.!?\n]{0,15}\b(training|starter|work) (kit|material|course|package)\b'
scam:
  - 'Pay a small fee to release the money.'
  - 'There is a processing fee of 50 dollars.'
  - 'Pay only the insurance of 150 first.'
  - 'Send the deposit first and we post the keys.'
  - 'Pay 10% before I start.'
  - 'The owner is abroad, and a courier brings the keys.'
  - 'Buy the training kit for 60 first.'
fine:
  - 'The school has a fee of 20 dollars for books.'
  - 'Shipping is free.'
  - 'I am abroad until Monday.'
links:
  - https://consumer.ftc.gov/articles/how-avoid-scam
---

## Why
First a small fee, then the next one. What they promise never comes.
