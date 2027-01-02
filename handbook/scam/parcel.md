---
title: It talks about a parcel with a problem
match:
  - '\b(parcel|package|delivery|shipment|item|order)\b[^!?\n]{0,70}\b(fee|unpaid|customs|could ?n.t be|could not be|cannot be|failed|on hold|held|suspended|incomplete|incorrect|wrong address|missing|reschedule)\b'
  - '\b(fee|customs|reschedule|confirm your address)\b[^.!?\n]{0,50}\b(parcel|package|delivery|shipment)\b'
  - '\b(could ?n''?t|could not|cannot|can''?t|unable to|failed to|tried to) deliver\b'
  - '\b(parcel|package|shipment)\b[^!?\n]{0,70}\b(tax|duty)\b'
scam:
  - 'Your package could not be delivered. Pay a fee of $1.99.'
  - 'Your parcel is on hold because of an incomplete address.'
  - 'There is a fee for your parcel.'
  - 'We couldn''t deliver your letter.'
  - 'Your package needs an import tax.'
fine:
  - 'Your parcel arrives tomorrow between 10:00 and 14:00.'
  - 'The package is at the door.'
  - 'The package from Taxi Ali is here.'
links:
  - https://consumer.ftc.gov/articles/how-recognize-and-report-spam-text-messages
---

## Why
They send this to everybody, because somebody always waits for a parcel. The small fee is only there to get your card.

## Check it like this
Open the website of the shop or the post yourself, and write the number of your parcel there.
