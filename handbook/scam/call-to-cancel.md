---
title: It wants you to call about something that you never bought
strong: yes
match:
  - '\bto (cancel|stop|dispute|get a refund)\b[^.!?\n]{0,30}\bcall\b'
  - '\bif (you did ?n''?t|you did not|this (was ?n''?t|was not|is ?n''?t|is not) you)\b[^.!?\n]{0,50}\bcall\b'
  - '\b(charged|renewed|order)\b[^!?\n]{0,60}[$€£] ?\d[^\n]{0,80}\bcall\b[^.!?\n]{0,15}\+?\d'
  - '\bnot you\?[^\n]{0,20}\bcall\b'
scam:
  - 'Your subscription was renewed. To cancel, call +1 888 555 0133.'
  - 'If this wasn''t you, call us now.'
  - 'You were charged $399.99. Please call +1 888 555 0133.'
  - 'Not you? Call +1 808 555 0144.'
fine:
  - 'Your order is ready. You can call me at noon.'
links:
  - https://consumer.ftc.gov/articles/how-spot-avoid-and-report-tech-support-scams
---

## Why
There is no order. On the phone, they want your bank data, or to get into your computer.

## Check it like this
Look into your bank app: is the money really gone? If not, nothing happened. Delete the message.
