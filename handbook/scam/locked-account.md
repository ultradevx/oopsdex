---
title: It says that your account has a problem
match:
  - '\b(account|card|profile|access|subscription|membership|wallet|number)\b[^.!?\n]{0,30}\b(was|is|has been|have been|will be|gets?)( temporarily| permanently)? (locked|blocked|suspended|limited|restricted|closed|deleted|disabled|deactivated|frozen|terminated|cancell?ed|on hold)\b'
  - '\b(unusual|suspicious|strange|unauthori[sz]ed|unknown) (activity|login|log-in|sign.?in|transaction|payment|device)\b'
  - '\b(copyright|community (standards|guidelines)) (violation|infringement|complaint)\b'
  - '\bpayment (was )?(declined|failed|unsuccessful)\b'
  - '\b(was|has been) used to (sign|log) ?in\b'
  - '\b(be|get|gets|getting|been) banned\b'
  - '\b(page|post|channel|profile|photos?|files?|data) (will be|is going to be|are going to be) (removed|deleted|closed)\b'
  - '\b(mailbox|inbox|storage|mail quota|icloud|email)\b[^.!?\n]{0,15}\b(is|are) (almost |nearly |completely )?full\b'
scam:
  - 'Your account was locked because of a strange login.'
  - 'Your card has been suspended.'
  - 'Your page has a copyright violation.'
  - 'Your payment was declined.'
  - 'Your ID was used to sign in on a new phone.'
  - 'Talk to the admin or you get banned.'
  - 'Your page will be removed tomorrow.'
  - 'Your mailbox is almost full.'
fine:
  - 'I closed my account last year.'
  - 'Your account is ready.'
links:
  - https://consumer.ftc.gov/articles/how-recognize-avoid-phishing-scams
---

## Why
This is the most used trick. Look at the account yourself, and not through the message.
