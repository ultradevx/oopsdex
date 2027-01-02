---
title: It makes you hurry
match:
  - '\b(you (only )?have|within|in the next|only|less than) (the next )?(\d+|one|two|three|a few|twenty.four) ?(hours?|hrs?|h|minutes?|mins?)\b'
  - '\b(act|respond|reply|call|click|pay|confirm|verify|update)\b[^.!?\n]{0,25}\b(now|immediately|urgently|at once|asap|today)\b'
  - '\b(final|last) (notice|warning|reminder|chance|attempt)\b'
  - '\b(urgent|urgently|immediately|expires (today|soon)|before it''?s too late)\b'
  - '\b(blocked|closed|deleted|suspended|expires?|removed|lost|deactivated|banned)\b[^.!?\n]{0,20}\b(in|within) (\d+ (hours?|minutes?)|[1-3] days?)\b'
  - '\b(cut|disconnected|switched off|turned off)\b[^.!?\n]{0,15}\b(tonight|today|in \d+ hours?)\b[^\n]{0,80}\b(paid|pay|bill|call)\b'
except:
  - '\b(arrives?|deliver(y|ed|s)?|answer|reply|respond|ready|ships?|shipped|call(ed)? you) (you )?(back )?(to you )?within\b'
scam:
  - 'You have 24 hours to answer.'
  - 'Final notice: pay today.'
  - 'Act now, before it is closed.'
  - 'This is urgent!'
  - 'It will be blocked in 12 hours.'
  - 'Your electricity will be cut tonight because the last bill wasn''t paid.'
fine:
  - 'Your parcel arrives within 24 hours.'
  - 'We answer within 2 hours.'
  - 'Your password expires in 10 days.'
  - 'The water is cut today for a repair.'
links:
  - https://consumer.ftc.gov/articles/how-recognize-avoid-phishing-scams
---

## Why
Who hurries doesn't check. Real companies give you time.
