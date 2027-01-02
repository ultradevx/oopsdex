---
title: It wants you to move your money
strong: yes
match:
  - '\b(move|transfer|send)\b[^.!?\n]{0,40}\bmoney\b[^.!?\n]{0,40}\b(safe|secure|new|another) account\b'
  - '\bsafe account\b'
  - '\b(bank (details|account)|account (details|number)|iban)\b[^.!?\n]{0,30}\b(has|have) changed\b'
  - '\bnew (bank (details|account)|iban)\b'
scam:
  - 'Transfer your money to a safe account today.'
  - 'Our bank details have changed. Please pay the invoice to the new account.'
  - 'This is our new IBAN.'
fine:
  - 'I opened an account at another bank.'
  - 'Please send the money when you can.'
links:
  - https://www.ncsc.gov.uk/section/respond-recover/business-payment-fraud
---

## Why
No bank and no police ever asks for this. There is no "safe account".

## Check it like this
Call your bank with the number on your card. For an invoice, call the company with the number that you know from before.
