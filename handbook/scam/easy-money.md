---
title: It promises easy money
strong: yes
match:
  - '\b(guaranteed|risk.?free|100 ?%) (daily |weekly |monthly )?(profits?|returns?|income|earnings)\b'
  - '\b(double|triple) your (money|bitcoins?|crypto|investment|deposit|btc|usdt)\b'
  - '\b(earn|make)\b[^.!?\n]{0,25}\d[^.!?\n]{0,25}\b(a|per|every|each|/) ?(day|hour|week)\b[^!?\n]{0,80}\b(from home|no experience|phone|online|easy|easily)\b'
  - '\b(from home|no experience|easy|part.?time)\b[^!?\n]{0,80}\b(earn|make|pays?)\b[^.!?\n]{0,25}\d[^.!?\n]{0,25}\b(a|per|every|each|/) ?(day|hour|week)\b'
  - '\b(like|review|rate|watch)\b[^.!?\n]{0,30}\b(videos?|products?|hotels?|apps?|posts?)\b[^.!?\n]{0,40}\b(earn|paid|pay|money)\b'
  - '\b(part.?time|remote|online|home) (job|work)\b[^!?\n]{0,120}\b(daily|per day|a day|usdt|every day)\b'
  - '\bturn(ed|s)? [$€£]?\d[\d.,]*k? ?([$€£]|dollars|usd|usdt)?[^.!?\n]{0,20} into [$€£]?\d'
  - '\b(gives?|giving) away\b[^.!?\n]{0,30}\b(btc|bitcoins?|eth|crypto|usdt|money|dollars)\b'
  - '\b(send|pay|deposit)\b[^.!?\n]{0,40}\b(and )?(get|receive) (back )?[^.!?\n]{0,15}\d'
  - '\b(work|job)\b[^!?\n]{0,60}\b(online|home|phone)\b[^!?\n]{0,100}\d[^.!?\n]{0,15}\b(a|per|every) ?(day|hour|week)\b'
  - '\bup to [$€£]?\d[\d.,]*[^.!?\n]{0,15}\b(a|per|every) ?(day|hour)\b'
  - '\b(put|invest|deposit)\b[^.!?\n]{0,15}\d[^.!?\n]{0,20}\b(and )?(take|get|withdraw|receive)\b[^.!?\n]{0,15}\d'
  - '\b(rate|review|like)\b[^\n]{0,60}\d[^.!?\n]{0,15}\b(for )?(each|every) (one|review|like|task|video)\b'
scam:
  - 'Earn $300 per day from home, no experience needed.'
  - 'Double your Bitcoin in one hour.'
  - 'We offer guaranteed daily profit.'
  - 'Just like YouTube videos and get paid.'
  - 'Easy work from home, we pay 200 dollars per day.'
  - 'We have a part-time job for you, you get 150 dollars daily.'
  - 'I turned 500$ into 9,000$ in a week.'
  - 'A rich man gives away 5000 BTC!'
  - 'Send 0.1 BTC and get back 0.2 BTC.'
  - 'You can work online and get 400 dollars a day.'
  - 'Get up to $500 a day.'
  - 'Put 200 in and take 900 out next week.'
  - 'Rate hotels on a map, 5 dollars for each one.'
fine:
  - 'The job pays 12 dollars per hour, from Monday to Friday.'
  - 'I watch videos all day.'
  - 'The part-time job is on Monday and Friday.'
links:
  - https://consumer.ftc.gov/consumer-alerts/2026/04/job-offer-text-probably-scam
---

## Why
Nobody gives away money. First you win a little, and then you pay and lose all of it.
