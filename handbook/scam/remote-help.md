---
title: It wants you to install a program for remote help
strong: yes
match:
  - '\b(install|download|open|start|run|get|use)\b[^.!?\n]{0,30}\b(any ?desk|team ?viewer|ultra ?viewer|rust ?desk|quick assist|supremo|screen ?connect|air ?droid)\b'
  - '\byour (computer|pc|device|laptop|phone|windows)\b[^.!?\n]{0,30}\b(is|has been|was) (infected|blocked|hacked|compromised|locked)\b'
  - '\byour (computer|pc|device|laptop|phone|windows|mac)\b[^.!?\n]{0,20}\bhas (a |\d+ |many )?(dangerous )?(virus(es)?|malware|trojans?)\b'
except:
  - '\b(never|don''?t|do not|not|nobody|no one|without)\b[^.!?\n]{0,40}\b(install|download|any ?desk|team ?viewer)\b'
scam:
  - 'Please install AnyDesk so that we can help you.'
  - 'Your computer has been infected. Call Microsoft now.'
  - 'Your computer has a virus!'
fine:
  - 'Our company uses TeamViewer in the meeting room.'
  - 'Is your computer new?'
links:
  - https://consumer.ftc.gov/articles/how-spot-avoid-and-report-tech-support-scams
---

## Why
With it, a stranger can use your computer, and open your bank.

## Check it like this
Did the company really write to you? Call the number on its website, and not the one in the message. Microsoft and Apple never call you about a virus.
