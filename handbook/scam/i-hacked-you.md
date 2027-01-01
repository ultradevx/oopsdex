---
title: It says that somebody hacked or filmed you
strong: yes
match:
  - '\bi(''ve| have)? (hacked|infected|got (full )?access to|gained access to)\b[^.!?\n]{0,30}\byour?\b'
  - '\bi(''ve| have)? (recorded|filmed|a (video|recording) of) you\b'
  - '\b(send|share|publish)\b[^.!?\n]{0,40}\b(to )?all (of )?your (contacts|friends|family)\b'
  - '\byour (webcam|camera)\b[^!?\n]{0,100}\b(pay|send|bitcoin|video)\b'
scam:
  - 'I hacked your computer and recorded you with your webcam.'
  - 'I will send the video to all your contacts.'
  - 'I have recorded you.'
  - 'Your webcam was on. Pay me 900 dollars.'
fine:
  - 'Your camera takes good pictures.'
  - 'Somebody hacked the school website.'
links:
  - https://www.ncsc.gov.uk/section/respond-recover/phishing
---

## Why
This text goes to millions of people, and nearly always nothing is true. Don't pay, and don't answer.

## Check it like this
An old password in the message comes from a website that lost it. Change it everywhere. If somebody really has private pictures of you, go to the police and don't pay.
