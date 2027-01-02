---
title: It wants to go on in another app
match:
  - '\b(text|message|write|write to|contact|add|chat with|reach|find|talk to) (me|us|him|her|my (manager|boss|assistant)|our (manager|agent|team))\b[^.!?\n]{0,20}\b(on|via|at|in|through) (whats ?app|telegram|signal|wechat|line)\b'
  - '\b(join|open) (our|my|the) (whats ?app|telegram) (group|channel|chat)\b'
scam:
  - 'Text me on WhatsApp for the job.'
  - 'Join our Telegram group.'
  - 'Write to our manager on Telegram.'
fine:
  - 'We have a WhatsApp group for the class.'
  - 'Telegram has an update.'
links:
  - https://consumer.ftc.gov/consumer-alerts/2026/04/job-offer-text-probably-scam
---

## Why
There, nobody checks the messages, and the first website can't help you.
