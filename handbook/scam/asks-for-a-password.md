---
title: It wants a password or the number of your card
strong: yes
match:
  - '\b(send|give|tell|confirm|verify|update|enter|provide|reply with|check|validate)\b[^.!?\n]{0,40}\b(passwords?|passcode|card (number|details)|cvv|bank(ing)? (details|information|data)|payment (details|information|method)|billing (details|information)|login (details|data)|social security|ssn)\b'
  - '\b(log|sign) ?in\b[^.!?\n]{0,20}\bwith your (password|email|account)\b'
except:
  - '\b(never|don''?t|do not|not|nobody|no one|without)\b[^.!?\n]{0,60}\b(passwords?|card|cvv|details|information)\b'
scam:
  - 'Please confirm your password to keep your account.'
  - 'Update your payment details now.'
  - 'Reply with your card number and the CVV.'
  - 'Log in with your password to read the message.'
fine:
  - 'You changed your password yesterday.'
  - 'Never give your password to anyone.'
  - 'I forgot my password again.'
links:
  - https://consumer.ftc.gov/articles/how-recognize-avoid-phishing-scams
---

## Why
Real companies never ask for this in a message.
