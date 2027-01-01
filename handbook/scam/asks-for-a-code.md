---
title: It wants a code from your phone
strong: yes
match:
  - '\b(send|give|tell|share|forward|read|text|reply)\b[^.!?\n]{0,30}\b((verification|login|log-in|security|sms|one.?time|confirmation|activation|whatsapp|\d.?digit) (code|number|pin)|otp|the code|that code|this code|code (you|that you) (get|got|receive|received))\b'
  - '\b(what''?s|what is|need|enter) the (\d.?digit |verification |sms |security )?code\b'
  - '\b(tell|send|give|read)\b[^.!?\n]{0,15}\bthe number (on|from) (your|the) (screen|phone)\b'
  - '\bscan (this|the|a) qr.?code\b[^.!?\n]{0,40}\b(confirm|verify|log ?in|sign ?in|account|unlock)\b'
except:
  - '\b(never|don''?t|do not|not|nobody|no one|without)\b[^.!?\n]{0,60}\bcode\b'
  - '\bcode (of|for) (the|our|my|your) (project|app|website|door|gate|wifi|wi-fi|homework)\b'
scam:
  - 'Please send me the 6 digit code that you get by SMS.'
  - 'Hi, I sent my code to you by mistake. Can you forward the code to me?'
  - 'Then send us the code that you get by SMS.'
  - 'What''s the 6 digit code?'
  - 'Tell me the number on your screen.'
  - 'Please scan this QR code to confirm your account.'
fine:
  - 'Your code is 482913. Don''t share this code with anyone.'
  - 'We will never ask you to send the verification code to us.'
  - 'Can you send me the code of the project?'
  - 'Scan the QR code to see the menu.'
links:
  - https://consumer.ftc.gov/articles/how-recognize-avoid-phishing-scams
---

## Why
With this code, somebody can log in as you. Nobody real asks for it.
